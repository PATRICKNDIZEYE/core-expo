package analytics

import (
	"sync"

	"github.com/patrickndizeye/expo-hub/internal/db"
)

// LiveBus is a fan-out pub/sub for the SSE stream that admins subscribe to.
// Publishers drop events for slow subscribers so a stuck browser can never
// backpressure the ingest path.
type LiveBus struct {
	mu   sync.RWMutex
	subs map[chan db.EventRow]struct{}
}

func NewLiveBus() *LiveBus {
	return &LiveBus{subs: make(map[chan db.EventRow]struct{})}
}

// Subscribe returns a receive-only channel and the cleanup func the caller
// must call (typically via defer) when done.
func (b *LiveBus) Subscribe() (<-chan db.EventRow, func()) {
	ch := make(chan db.EventRow, 64)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
	b.mu.Unlock()
	return ch, func() {
		b.mu.Lock()
		delete(b.subs, ch)
		close(ch)
		b.mu.Unlock()
	}
}

func (b *LiveBus) Publish(e db.EventRow) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for ch := range b.subs {
		select {
		case ch <- e:
		default:
			// Subscriber is behind; drop rather than block.
		}
	}
}
