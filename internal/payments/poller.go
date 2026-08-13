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
				pend, err := repo.ListPending(ctx, 100)
				if err != nil {
					log.Warn("payments poll list", slog.Any("err", err))
					continue
				}
				for _, p := range pend {
					st, err := c.PaymentStatus(ctx, p.RefID, p.TID)
					if err != nil {
						log.Warn("payments poll status", slog.String("refid", p.RefID), slog.Any("err", err))
						continue
					}
					if st.Status != StatusSuccess && st.Status != StatusFailed {
						continue
					}
					if st.RID != "" && st.RID != p.RefID {
						_ = repo.SetGatewayRefs(ctx, p.ID, st.RID, p.TID)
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
				boostPend, err := boosts.ListPending(ctx, 100)
				if err != nil {
					log.Warn("boost payments poll list", slog.Any("err", err))
					continue
				}
				for _, p := range boostPend {
					st, err := c.PaymentStatus(ctx, p.RefID, p.TID)
					if err != nil {
						log.Warn("boost payments poll status", slog.String("refid", p.RefID), slog.Any("err", err))
						continue
					}
					if st.Status != StatusSuccess && st.Status != StatusFailed {
						continue
					}
					if st.RID != "" && st.RID != p.RefID {
						_ = boosts.SetPaymentRefs(ctx, p.ID, st.RID, p.TID)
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
