// Package analytics runs a buffered ingest pipeline so a single visitor
// interaction never blocks on a database write, and a burst of traffic gets
// coalesced into batched INSERTs instead of N round trips.
package analytics

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/patrickndizeye/expo-hub/internal/db"
)

// Ingestor accepts EventRows through Push and writes them to Postgres in
// small batches. It is safe for concurrent use.
type Ingestor struct {
	repo     *db.AnalyticsRepo
	log      *slog.Logger
	live     *LiveBus
	ch       chan db.EventRow
	batchMax int
	flushDur time.Duration
	wg       sync.WaitGroup
	stop     chan struct{}
}

func NewIngestor(repo *db.AnalyticsRepo, log *slog.Logger, live *LiveBus) *Ingestor {
	return &Ingestor{
		repo:     repo,
		log:      log,
		live:     live,
		ch:       make(chan db.EventRow, 4096),
		batchMax: 200,
		flushDur: 500 * time.Millisecond,
		stop:     make(chan struct{}),
	}
}

// Push enqueues an event. Non-blocking: if the buffer is full the event is
// dropped and a metric-worthy log line is emitted. Prefer this over InsertEvent
// for anything on the hot request path.
func (in *Ingestor) Push(e db.EventRow) {
	select {
	case in.ch <- e:
	default:
		in.log.Warn("analytics buffer full; dropping event", slog.String("kind", e.Kind))
	}
	// Fan out to any live SSE listeners immediately; they see even dropped events.
	if in.live != nil {
		in.live.Publish(e)
	}
}

func (in *Ingestor) Start(ctx context.Context) {
	in.wg.Add(1)
	go in.loop(ctx)
}

// Stop flushes and blocks until the worker exits.
func (in *Ingestor) Stop() {
	close(in.stop)
	in.wg.Wait()
}

func (in *Ingestor) loop(ctx context.Context) {
	defer in.wg.Done()
	buf := make([]db.EventRow, 0, in.batchMax)
	t := time.NewTicker(in.flushDur)
	defer t.Stop()

	flush := func() {
		if len(buf) == 0 {
			return
		}
		fctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if err := in.repo.BatchInsert(fctx, buf); err != nil {
			in.log.Error("analytics batch insert", slog.Any("err", err), slog.Int("n", len(buf)))
		}
		buf = buf[:0]
	}

	for {
		select {
		case <-in.stop:
			// Drain what's in the channel then flush.
			for {
				select {
				case e := <-in.ch:
					buf = append(buf, e)
					if len(buf) >= in.batchMax {
						flush()
					}
				default:
					flush()
					return
				}
			}
		case <-ctx.Done():
			flush()
			return
		case <-t.C:
			flush()
		case e := <-in.ch:
			buf = append(buf, e)
			if len(buf) >= in.batchMax {
				flush()
			}
		}
	}
}
