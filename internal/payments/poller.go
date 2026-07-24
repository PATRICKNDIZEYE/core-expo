package payments

import (
	"context"
	"log/slog"
	"time"

	"github.com/patrickndizeye/expo-hub/internal/db"
)

// StartPoller reconciles PENDING collections against the gateway on a fixed
// interval. XentriPay confirms MoMo payments asynchronously, so besides the
// browser polling /my/pay/status this catches payments completed after the
// exhibitor closed the tab. No-op when the client is disabled.
func StartPoller(ctx context.Context, c *Client, repo *db.PaymentRepo, boosts *db.DealBoostRepo, log *slog.Logger) {
	if !c.Enabled() {
		log.Info("payments poller disabled (no XENTRIPAY_API_KEY)")
		return
	}
	go func() {
		t := time.NewTicker(45 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if n, err := repo.ExpireSilentPending(ctx, 3*time.Minute); err != nil {
					log.Warn("payments expire silent", slog.Any("err", err))
				} else if n > 0 {
					log.Info("silent payment attempts expired", slog.Int64("count", n))
				}
				pend, err := repo.ListPending(ctx, 100)
				if err != nil {
					log.Warn("payments poll list", slog.Any("err", err))
					continue
				}
				for _, p := range pend {
					st, err := c.CollectionStatus(ctx, p.RefID)
					if err != nil {
						log.Warn("payments poll status", slog.String("refid", p.RefID), slog.Any("err", err))
						continue
					}
					if st.Status != StatusSuccess && st.Status != StatusFailed {
						continue
					}
					var uerr error
					if st.Status == StatusSuccess {
						// Settles the payment AND publishes the exhibitor's listing.
						uerr = repo.MarkSuccess(ctx, p.ID)
					} else {
						uerr = repo.SetStatus(ctx, p.ID, st.Status)
					}
					if uerr != nil {
						log.Warn("payments poll update", slog.Any("err", uerr))
					} else {
						log.Info("payment reconciled",
							slog.String("refid", p.RefID), slog.String("status", st.Status))
					}
				}
				if n, err := boosts.ExpireSilentPending(ctx, 3*time.Minute); err != nil {
					log.Warn("boost payments expire silent", slog.Any("err", err))
				} else if n > 0 {
					log.Info("silent boost payment attempts expired", slog.Int64("count", n))
				}
				boostPend, err := boosts.ListPending(ctx, 100)
				if err != nil {
					log.Warn("boost payments poll list", slog.Any("err", err))
					continue
				}
				for _, p := range boostPend {
					st, err := c.CollectionStatus(ctx, p.RefID)
					if err != nil {
						log.Warn("boost payments poll status", slog.String("refid", p.RefID), slog.Any("err", err))
						continue
					}
					if st.Status != StatusSuccess && st.Status != StatusFailed {
						continue
					}
					if err := boosts.SetPaymentStatus(ctx, p.ID, st.Status); err != nil {
						log.Warn("boost payments poll update", slog.Any("err", err))
					} else {
						log.Info("boost payment reconciled", slog.String("refid", p.RefID), slog.String("status", st.Status))
					}
				}
			}
		}
	}()
}
