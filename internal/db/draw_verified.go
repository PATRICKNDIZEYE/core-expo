package db

import (
	"context"
)

// StartVerifiedEntry persists a Rwandan phone account already validated by
// XentriPay. The draw collects no email and uses no OTP.
func (r *DrawRepo) StartVerifiedEntry(ctx context.Context, in StartDrawEntryInput) (DrawEntry, error) {
	var e DrawEntry
	err := scanDrawEntry(r.Pool.QueryRow(ctx, `
		INSERT INTO draw_entries (
			campaign_id, name, phone, email, visitor_hash, ip_hash, entry_token_hash,
			otp_hash, otp_expires_at, otp_sent_at, verified_at, referral_code,
			referred_by, referral_channel, risk_status, status
		) VALUES ($1,$2,$3,'',$4,$5,$6,NULL,NULL,NULL,now(),$7,$8,NULLIF($9,''),$10,'verified')
		ON CONFLICT (campaign_id, phone) DO UPDATE SET
			name=EXCLUDED.name, email='', visitor_hash=EXCLUDED.visitor_hash,
			ip_hash=EXCLUDED.ip_hash, entry_token_hash=EXCLUDED.entry_token_hash,
			otp_hash=NULL, otp_expires_at=NULL, otp_attempts=0, otp_sent_at=NULL,
			verified_at=COALESCE(draw_entries.verified_at, now()),
			referred_by=COALESCE(draw_entries.referred_by, EXCLUDED.referred_by),
			referral_channel=COALESCE(draw_entries.referral_channel, EXCLUDED.referral_channel),
			risk_status=CASE WHEN draw_entries.risk_status='blocked' THEN 'blocked'
				WHEN draw_entries.risk_status='review' OR EXCLUDED.risk_status='review' THEN 'review'
				ELSE 'clear' END,
			status=CASE WHEN draw_entries.status='pending' THEN 'verified' ELSE draw_entries.status END,
			updated_at=now()
		RETURNING `+drawEntryCols,
		in.CampaignID, in.Name, in.Phone, in.VisitorHash, in.IPHash,
		in.TokenHash, in.ReferralCode, in.ReferredBy, in.ReferralChannel, in.RiskStatus), &e)
	return e, err
}
