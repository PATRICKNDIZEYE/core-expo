package db

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DrawRepo struct{ Pool *pgxpool.Pool }

func NewDrawRepo(pool *pgxpool.Pool) *DrawRepo { return &DrawRepo{Pool: pool} }

type DrawCampaign struct {
	ID               uuid.UUID
	ExpoID           string
	Title            string
	TitleRW          string
	Description      string
	DescriptionRW    string
	Prize            string
	PrizeRW          string
	ShareMessage     string
	ShareMessageRW   string
	ShareMessageFR   string
	StartsAt         time.Time
	ClosesAt         time.Time
	DrawAt           time.Time
	Status           string
	MinVerifiedTasks int
	WinnerCount      int
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

const drawCampaignCols = `id, expo_id, title, title_rw, description, description_rw,
	prize, prize_rw, share_message, share_message_rw, share_message_fr,
	starts_at, closes_at, draw_at, status,
	min_verified_tasks, winner_count, created_at, updated_at`

func scanDrawCampaign(row pgx.Row, c *DrawCampaign) error {
	return row.Scan(&c.ID, &c.ExpoID, &c.Title, &c.TitleRW, &c.Description,
		&c.DescriptionRW, &c.Prize, &c.PrizeRW, &c.ShareMessage,
		&c.ShareMessageRW, &c.ShareMessageFR, &c.StartsAt, &c.ClosesAt,
		&c.DrawAt, &c.Status, &c.MinVerifiedTasks, &c.WinnerCount, &c.CreatedAt,
		&c.UpdatedAt)
}

func (r *DrawRepo) PublicCampaign(ctx context.Context, expoID string, now time.Time) (DrawCampaign, error) {
	var c DrawCampaign
	err := scanDrawCampaign(r.Pool.QueryRow(ctx, `SELECT `+drawCampaignCols+`
		FROM draw_campaigns WHERE expo_id=$1 AND status='open'
		AND starts_at <= $2 AND closes_at > $2 ORDER BY starts_at DESC LIMIT 1`, expoID, now), &c)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNotFound
	}
	return c, err
}

func (r *DrawRepo) AdminCampaign(ctx context.Context, expoID string) (DrawCampaign, error) {
	var c DrawCampaign
	err := scanDrawCampaign(r.Pool.QueryRow(ctx, `SELECT `+drawCampaignCols+`
		FROM draw_campaigns WHERE expo_id=$1 ORDER BY (status='open') DESC, created_at DESC LIMIT 1`, expoID), &c)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNotFound
	}
	return c, err
}

func (r *DrawRepo) UpdateCampaign(ctx context.Context, c DrawCampaign) error {
	ct, err := r.Pool.Exec(ctx, `UPDATE draw_campaigns SET
		title=$2, title_rw=$3, description=$4, description_rw=$5,
		prize=$6, prize_rw=$7, share_message=$8, share_message_rw=$9,
		share_message_fr=$10, starts_at=$11, closes_at=$12, draw_at=$13,
		status=$14, min_verified_tasks=$15, winner_count=$16, updated_at=now()
		WHERE id=$1`, c.ID, c.Title, c.TitleRW, c.Description, c.DescriptionRW,
		c.Prize, c.PrizeRW, c.ShareMessage, c.ShareMessageRW, c.ShareMessageFR,
		c.StartsAt, c.ClosesAt, c.DrawAt, c.Status, c.MinVerifiedTasks,
		c.WinnerCount)
	if err == nil && ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

type DrawTask struct {
	ID             uuid.UUID
	CampaignID     uuid.UUID
	Code           string
	Channel        string
	Verification   string
	Title          string
	TitleRW        string
	Instructions   string
	InstructionsRW string
	TicketsAwarded int
	IsActive       bool
	DisplayOrder   int
	ClaimStatus    string
	EvidenceURL    string
}

const drawTaskCols = `id, campaign_id, code, channel, verification, title, title_rw,
	instructions, instructions_rw, tickets_awarded, is_active, display_order`

func scanDrawTask(row pgx.Row, t *DrawTask) error {
	return row.Scan(&t.ID, &t.CampaignID, &t.Code, &t.Channel, &t.Verification,
		&t.Title, &t.TitleRW, &t.Instructions, &t.InstructionsRW,
		&t.TicketsAwarded, &t.IsActive, &t.DisplayOrder)
}

func (r *DrawRepo) Tasks(ctx context.Context, campaignID uuid.UUID, activeOnly bool) ([]DrawTask, error) {
	rows, err := r.Pool.Query(ctx, `SELECT `+drawTaskCols+` FROM draw_tasks
		WHERE campaign_id=$1 AND (NOT $2 OR is_active) ORDER BY display_order, created_at`, campaignID, activeOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DrawTask
	for rows.Next() {
		var t DrawTask
		if err := scanDrawTask(rows, &t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *DrawRepo) UpdateTask(ctx context.Context, campaignID uuid.UUID, t DrawTask) error {
	ct, err := r.Pool.Exec(ctx, `UPDATE draw_tasks SET title=$3, title_rw=$4,
		instructions=$5, instructions_rw=$6, tickets_awarded=$7, is_active=$8,
		updated_at=now() WHERE id=$1 AND campaign_id=$2`, t.ID, campaignID,
		t.Title, t.TitleRW, t.Instructions, t.InstructionsRW, t.TicketsAwarded, t.IsActive)
	if err == nil && ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

type DrawEntry struct {
	ID              uuid.UUID
	CampaignID      uuid.UUID
	Name            string
	Phone           string
	Email           string
	VisitorHash     []byte
	IPHash          []byte
	TokenHash       []byte
	OTPHash         []byte
	OTPExpiresAt    *time.Time
	OTPAttempts     int
	OTPSentAt       *time.Time
	VerifiedAt      *time.Time
	ReferralCode    string
	ReferredBy      *uuid.UUID
	ReferralChannel string
	RiskStatus      string
	Status          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	VerifiedTasks   int
	TicketCount     int
}

const drawEntryCols = `id, campaign_id, name, phone, email, visitor_hash, ip_hash,
	entry_token_hash, COALESCE(otp_hash,''::bytea), otp_expires_at, otp_attempts,
	otp_sent_at, verified_at, referral_code, referred_by, COALESCE(referral_channel,''),
	risk_status, status, created_at, updated_at`

func scanDrawEntry(row pgx.Row, e *DrawEntry) error {
	return row.Scan(&e.ID, &e.CampaignID, &e.Name, &e.Phone, &e.Email,
		&e.VisitorHash, &e.IPHash, &e.TokenHash, &e.OTPHash, &e.OTPExpiresAt,
		&e.OTPAttempts, &e.OTPSentAt, &e.VerifiedAt, &e.ReferralCode,
		&e.ReferredBy, &e.ReferralChannel, &e.RiskStatus, &e.Status,
		&e.CreatedAt, &e.UpdatedAt)
}

type StartDrawEntryInput struct {
	CampaignID      uuid.UUID
	Name            string
	Phone           string
	Email           string
	VisitorHash     []byte
	IPHash          []byte
	TokenHash       []byte
	OTPHash         []byte
	OTPExpiresAt    time.Time
	ReferralCode    string
	ReferredBy      *uuid.UUID
	ReferralChannel string
	RiskStatus      string
}

func (r *DrawRepo) StartEntry(ctx context.Context, in StartDrawEntryInput) (DrawEntry, error) {
	var e DrawEntry
	err := scanDrawEntry(r.Pool.QueryRow(ctx, `
		INSERT INTO draw_entries (
			campaign_id, name, phone, email, visitor_hash, ip_hash, entry_token_hash,
			otp_hash, otp_expires_at, otp_sent_at, referral_code, referred_by,
			referral_channel, risk_status
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,now(),$10,$11,NULLIF($12,''),$13)
		ON CONFLICT (campaign_id, phone) DO UPDATE SET
			name=EXCLUDED.name, email=EXCLUDED.email, visitor_hash=EXCLUDED.visitor_hash,
			ip_hash=EXCLUDED.ip_hash, entry_token_hash=EXCLUDED.entry_token_hash,
			otp_hash=EXCLUDED.otp_hash, otp_expires_at=EXCLUDED.otp_expires_at,
			otp_attempts=0, otp_sent_at=now(),
			referred_by=COALESCE(draw_entries.referred_by, EXCLUDED.referred_by),
			referral_channel=COALESCE(draw_entries.referral_channel, EXCLUDED.referral_channel),
			risk_status=CASE WHEN draw_entries.risk_status='blocked' THEN 'blocked'
				WHEN draw_entries.risk_status='review' OR EXCLUDED.risk_status='review' THEN 'review'
				ELSE 'clear' END,
			updated_at=now()
		RETURNING `+drawEntryCols,
		in.CampaignID, in.Name, in.Phone, in.Email, in.VisitorHash, in.IPHash,
		in.TokenHash, in.OTPHash, in.OTPExpiresAt, in.ReferralCode,
		in.ReferredBy, in.ReferralChannel, in.RiskStatus), &e)
	return e, err
}

func (r *DrawRepo) EntryByToken(ctx context.Context, tokenHash []byte) (DrawEntry, error) {
	var e DrawEntry
	err := scanDrawEntry(r.Pool.QueryRow(ctx, `SELECT `+drawEntryCols+`
		FROM draw_entries WHERE entry_token_hash=$1`, tokenHash), &e)
	if errors.Is(err, pgx.ErrNoRows) {
		return e, ErrNotFound
	}
	return e, err
}

func (r *DrawRepo) OTPRecentlySent(ctx context.Context, campaignID uuid.UUID, phone string, since time.Time) (bool, error) {
	var recent bool
	err := r.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM draw_entries
		WHERE campaign_id=$1 AND phone=$2 AND otp_hash IS NOT NULL AND otp_sent_at > $3)`,
		campaignID, phone, since).Scan(&recent)
	return recent, err
}

func (r *DrawRepo) ReferrerByCode(ctx context.Context, campaignID uuid.UUID, code string) (DrawEntry, error) {
	var e DrawEntry
	err := scanDrawEntry(r.Pool.QueryRow(ctx, `SELECT `+drawEntryCols+`
		FROM draw_entries WHERE campaign_id=$1 AND referral_code=$2 AND verified_at IS NOT NULL`, campaignID, code), &e)
	if errors.Is(err, pgx.ErrNoRows) {
		return e, ErrNotFound
	}
	return e, err
}

func (r *DrawRepo) FailOTP(ctx context.Context, id uuid.UUID) error {
	_, err := r.Pool.Exec(ctx, `UPDATE draw_entries SET otp_attempts=otp_attempts+1,
		updated_at=now() WHERE id=$1`, id)
	return err
}

func issueClaimTickets(ctx context.Context, tx pgx.Tx, claimID, entryID, campaignID uuid.UUID, count int) error {
	for i := 1; i <= count; i++ {
		source := fmt.Sprintf("claim:%s:%d", claimID, i)
		_, err := tx.Exec(ctx, `INSERT INTO draw_tickets
			(campaign_id, entry_id, claim_id, ticket_code, source_key)
			VALUES ($1,$2,$3,'EXPO-' || to_char(nextval('draw_ticket_number_seq'),'FM000000000'),$4)
			ON CONFLICT (campaign_id, source_key) DO NOTHING`, campaignID, entryID, claimID, source)
		if err != nil {
			return err
		}
	}
	return nil
}

func recomputeDrawQualification(ctx context.Context, tx pgx.Tx, entryID uuid.UUID) error {
	var campaignID uuid.UUID
	var verified bool
	var risk, status string
	var required, completed int
	err := tx.QueryRow(ctx, `
		SELECT e.campaign_id, e.verified_at IS NOT NULL, e.risk_status, e.status,
		       c.min_verified_tasks,
		       COUNT(cl.id) FILTER (WHERE cl.status='verified' AND t.is_active)::int
		FROM draw_entries e
		JOIN draw_campaigns c ON c.id=e.campaign_id
		LEFT JOIN draw_task_claims cl ON cl.entry_id=e.id
		LEFT JOIN draw_tasks t ON t.id=cl.task_id
		WHERE e.id=$1
		GROUP BY e.campaign_id, e.verified_at, e.risk_status, e.status, c.min_verified_tasks`, entryID,
	).Scan(&campaignID, &verified, &risk, &status, &required, &completed)
	if err != nil {
		return err
	}
	if status == "rejected" || status == "winner" || !verified || risk == "blocked" {
		return nil
	}
	if completed >= required && risk == "clear" {
		if _, err := tx.Exec(ctx, `UPDATE draw_entries SET status='qualified', updated_at=now() WHERE id=$1`, entryID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO draw_tickets
			(campaign_id, entry_id, ticket_code, source_key)
			VALUES ($1,$2,'EXPO-' || to_char(nextval('draw_ticket_number_seq'),'FM000000000'),$3)
			ON CONFLICT (campaign_id, source_key) DO NOTHING`, campaignID, entryID, "base:"+entryID.String())
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE draw_entries SET status='verified', updated_at=now() WHERE id=$1`, entryID)
	return err
}

// VerifyEntry verifies the entrant and atomically credits the referrer only
// when this is a distinct, low-risk phone/browser referral.
func (r *DrawRepo) VerifyEntry(ctx context.Context, entryID uuid.UUID) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var campaignID uuid.UUID
	var referredBy *uuid.UUID
	var channel, risk string
	err = tx.QueryRow(ctx, `UPDATE draw_entries SET verified_at=COALESCE(verified_at,now()),
		otp_hash=NULL, otp_expires_at=NULL, otp_attempts=0, status=CASE WHEN status='pending' THEN 'verified' ELSE status END,
		updated_at=now() WHERE id=$1
		RETURNING campaign_id, referred_by, COALESCE(referral_channel,''), risk_status`, entryID,
	).Scan(&campaignID, &referredBy, &channel, &risk)
	if err != nil {
		return err
	}

	if referredBy != nil && risk == "clear" && channel != "" {
		var taskID uuid.UUID
		var award int
		err := tx.QueryRow(ctx, `SELECT id, tickets_awarded FROM draw_tasks
			WHERE campaign_id=$1 AND channel=$2 AND verification='qualified_referral' AND is_active`,
			campaignID, channel).Scan(&taskID, &award)
		if err == nil {
			var claimID uuid.UUID
			err = tx.QueryRow(ctx, `INSERT INTO draw_task_claims
				(entry_id, task_id, source_entry_id, status)
				VALUES ($1,$2,$3,'verified')
				ON CONFLICT DO NOTHING
				RETURNING id`, *referredBy, taskID, entryID).Scan(&claimID)
			if err == nil {
				if err := issueClaimTickets(ctx, tx, claimID, *referredBy, campaignID, award); err != nil {
					return err
				}
				if err := recomputeDrawQualification(ctx, tx, *referredBy); err != nil {
					return err
				}
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
	}
	if err := recomputeDrawQualification(ctx, tx, entryID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *DrawRepo) EntryTasks(ctx context.Context, entryID, campaignID uuid.UUID) ([]DrawTask, error) {
	rows, err := r.Pool.Query(ctx, `SELECT t.id, t.campaign_id, t.code, t.channel,
		t.verification, t.title, t.title_rw, t.instructions, t.instructions_rw,
		t.tickets_awarded, t.is_active, t.display_order,
		COALESCE(cl.status,''), COALESCE(cl.evidence_url,'')
		FROM draw_tasks t LEFT JOIN draw_task_claims cl ON cl.task_id=t.id AND cl.entry_id=$1
		WHERE t.campaign_id=$2 AND t.is_active ORDER BY t.display_order`, entryID, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DrawTask
	for rows.Next() {
		var t DrawTask
		if err := rows.Scan(&t.ID, &t.CampaignID, &t.Code, &t.Channel, &t.Verification,
			&t.Title, &t.TitleRW, &t.Instructions, &t.InstructionsRW, &t.TicketsAwarded,
			&t.IsActive, &t.DisplayOrder, &t.ClaimStatus, &t.EvidenceURL); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *DrawRepo) EntryTickets(ctx context.Context, entryID uuid.UUID) ([]string, error) {
	rows, err := r.Pool.Query(ctx, `SELECT ticket_code FROM draw_tickets
		WHERE entry_id=$1 AND is_active ORDER BY created_at, ticket_code`, entryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		out = append(out, code)
	}
	return out, rows.Err()
}

// DrawEntryProgress is the visitor-facing, server-backed state between sharing
// a personal link and receiving a draw ticket. Link opens are intentionally
// separate from verified referrals: opening a link alone does not qualify an
// entry until the recipient registers and verifies a unique Mobile Money number.
type DrawEntryProgress struct {
	RequiredTasks     int
	VerifiedTasks     int
	PendingReviews    int
	LinkOpens         int
	VerifiedReferrals int
	TicketCount       int
}

func (r *DrawRepo) EntryProgress(ctx context.Context, entryID uuid.UUID) (DrawEntryProgress, error) {
	var p DrawEntryProgress
	err := r.Pool.QueryRow(ctx, `
		SELECT c.min_verified_tasks,
			(SELECT COUNT(*)::int FROM draw_task_claims cl
				JOIN draw_tasks t ON t.id=cl.task_id
				WHERE cl.entry_id=e.id AND cl.status='verified' AND t.is_active),
			(SELECT COUNT(*)::int FROM draw_task_claims cl
				JOIN draw_tasks t ON t.id=cl.task_id
				WHERE cl.entry_id=e.id AND cl.status='pending' AND t.is_active),
			(SELECT COUNT(DISTINCT h.visitor_hash)::int FROM draw_referral_hits h
				WHERE h.referrer_entry_id=e.id AND h.visitor_hash <> e.visitor_hash),
			(SELECT COUNT(*)::int FROM draw_task_claims cl
				WHERE cl.entry_id=e.id AND cl.status='verified' AND cl.source_entry_id IS NOT NULL),
			(SELECT COUNT(*)::int FROM draw_tickets tk
				WHERE tk.entry_id=e.id AND tk.is_active)
		FROM draw_entries e
		JOIN draw_campaigns c ON c.id=e.campaign_id
		WHERE e.id=$1`, entryID).Scan(&p.RequiredTasks, &p.VerifiedTasks,
		&p.PendingReviews, &p.LinkOpens, &p.VerifiedReferrals, &p.TicketCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

func (r *DrawRepo) SubmitEvidence(ctx context.Context, entryID, taskID, campaignID uuid.UUID, evidenceURL string) error {
	ct, err := r.Pool.Exec(ctx, `INSERT INTO draw_task_claims (entry_id,task_id,evidence_url,status)
		SELECT $1,t.id,$4,'pending' FROM draw_tasks t
		WHERE t.id=$2 AND t.campaign_id=$3 AND t.is_active AND t.verification='manual_url'
		ON CONFLICT (entry_id,task_id) DO UPDATE SET evidence_url=EXCLUDED.evidence_url,
			status='pending', reviewed_by=NULL, review_note='', updated_at=now()`,
		entryID, taskID, campaignID, evidenceURL)
	if err == nil && ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

func (r *DrawRepo) RecordReferralHit(ctx context.Context, campaignID, referrerID uuid.UUID, channel string, visitorHash, ipHash []byte) error {
	_, err := r.Pool.Exec(ctx, `INSERT INTO draw_referral_hits
		(campaign_id,referrer_entry_id,channel,visitor_hash,ip_hash) VALUES ($1,$2,$3,$4,$5)`,
		campaignID, referrerID, channel, visitorHash, ipHash)
	return err
}

type DrawAdminStats struct {
	TotalEntries     int64
	VerifiedEntries  int64
	QualifiedEntries int64
	ReviewClaims     int64
	ActiveTickets    int64
}

func (r *DrawRepo) AdminStats(ctx context.Context, campaignID uuid.UUID) (DrawAdminStats, error) {
	var s DrawAdminStats
	err := r.Pool.QueryRow(ctx, `SELECT
		(SELECT COUNT(*) FROM draw_entries WHERE campaign_id=$1),
		(SELECT COUNT(*) FROM draw_entries WHERE campaign_id=$1 AND verified_at IS NOT NULL),
		(SELECT COUNT(*) FROM draw_entries WHERE campaign_id=$1 AND status IN ('qualified','winner')),
		(SELECT COUNT(*) FROM draw_task_claims cl JOIN draw_tasks t ON t.id=cl.task_id WHERE t.campaign_id=$1 AND cl.status='pending'),
		(SELECT COUNT(*) FROM draw_tickets WHERE campaign_id=$1 AND is_active)`, campaignID,
	).Scan(&s.TotalEntries, &s.VerifiedEntries, &s.QualifiedEntries, &s.ReviewClaims, &s.ActiveTickets)
	return s, err
}

type DrawAdminEntry struct {
	DrawEntry
	Claims      int
	Pending     int
	TicketCount int
	Referrals   int
}

func (r *DrawRepo) AdminEntries(ctx context.Context, campaignID uuid.UUID, status string, limit int) ([]DrawAdminEntry, error) {
	rows, err := r.Pool.Query(ctx, `SELECT `+drawEntryCols+`,
		COUNT(DISTINCT cl.id) FILTER (WHERE cl.status='verified')::int,
		COUNT(DISTINCT cl.id) FILTER (WHERE cl.status='pending')::int,
		COUNT(DISTINCT tk.id) FILTER (WHERE tk.is_active)::int,
		COUNT(DISTINCT child.id) FILTER (WHERE child.verified_at IS NOT NULL)::int
		FROM draw_entries e
		LEFT JOIN draw_task_claims cl ON cl.entry_id=e.id
		LEFT JOIN draw_tickets tk ON tk.entry_id=e.id
		LEFT JOIN draw_entries child ON child.referred_by=e.id
		WHERE e.campaign_id=$1 AND ($2='' OR e.status=$2)
		GROUP BY e.id ORDER BY e.created_at DESC LIMIT $3`, campaignID, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DrawAdminEntry
	for rows.Next() {
		var e DrawAdminEntry
		if err := rows.Scan(&e.ID, &e.CampaignID, &e.Name, &e.Phone, &e.Email,
			&e.VisitorHash, &e.IPHash, &e.TokenHash, &e.OTPHash, &e.OTPExpiresAt,
			&e.OTPAttempts, &e.OTPSentAt, &e.VerifiedAt, &e.ReferralCode,
			&e.ReferredBy, &e.ReferralChannel, &e.RiskStatus, &e.Status,
			&e.CreatedAt, &e.UpdatedAt, &e.Claims, &e.Pending, &e.TicketCount, &e.Referrals); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

type DrawAdminClaim struct {
	ID          uuid.UUID
	EntryID     uuid.UUID
	EntryName   string
	Phone       string
	TaskTitle   string
	Channel     string
	EvidenceURL string
	Status      string
	CreatedAt   time.Time
}

func (r *DrawRepo) AdminClaims(ctx context.Context, campaignID uuid.UUID, limit int) ([]DrawAdminClaim, error) {
	rows, err := r.Pool.Query(ctx, `SELECT cl.id,e.id,e.name,e.phone,t.title,t.channel,
		cl.evidence_url,cl.status,cl.created_at
		FROM draw_task_claims cl JOIN draw_entries e ON e.id=cl.entry_id
		JOIN draw_tasks t ON t.id=cl.task_id
		WHERE t.campaign_id=$1 AND t.verification='manual_url'
		ORDER BY (cl.status='pending') DESC, cl.created_at DESC LIMIT $2`, campaignID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DrawAdminClaim
	for rows.Next() {
		var c DrawAdminClaim
		if err := rows.Scan(&c.ID, &c.EntryID, &c.EntryName, &c.Phone, &c.TaskTitle,
			&c.Channel, &c.EvidenceURL, &c.Status, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *DrawRepo) ReviewClaim(ctx context.Context, campaignID, claimID, adminID uuid.UUID, approve bool, note string) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	status := "rejected"
	if approve {
		status = "verified"
	}
	var entryID, taskCampaignID uuid.UUID
	var award int
	err = tx.QueryRow(ctx, `UPDATE draw_task_claims cl SET status=$3, reviewed_by=$4,
		review_note=$5, updated_at=now() FROM draw_tasks t
		WHERE cl.id=$1 AND cl.task_id=t.id AND t.campaign_id=$2
		RETURNING cl.entry_id,t.campaign_id,t.tickets_awarded`, claimID, campaignID, status, adminID, note,
	).Scan(&entryID, &taskCampaignID, &award)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if approve {
		if err := issueClaimTickets(ctx, tx, claimID, entryID, taskCampaignID, award); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(ctx, `UPDATE draw_tickets SET is_active=false WHERE claim_id=$1`, claimID); err != nil {
			return err
		}
	}
	if err := recomputeDrawQualification(ctx, tx, entryID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *DrawRepo) SetEntryStatus(ctx context.Context, campaignID, entryID uuid.UUID, status string) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	ct, err := tx.Exec(ctx, `UPDATE draw_entries SET status=$3,
		risk_status=CASE WHEN $3='rejected' THEN 'blocked' ELSE risk_status END,
		updated_at=now() WHERE id=$1 AND campaign_id=$2`, entryID, campaignID, status)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	if status == "rejected" {
		if _, err := tx.Exec(ctx, `UPDATE draw_tickets SET is_active=false WHERE entry_id=$1`, entryID); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(ctx, `UPDATE draw_entries SET risk_status='clear' WHERE id=$1`, entryID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE draw_tickets SET is_active=true WHERE entry_id=$1`, entryID); err != nil {
			return err
		}
		if err := recomputeDrawQualification(ctx, tx, entryID); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	// A reviewed same-network entrant was deliberately held back before
	// referral credit. Re-run the idempotent verification path after staff
	// clears the risk flag so the referrer receives the earned claim.
	if status != "rejected" {
		return r.VerifyEntry(ctx, entryID)
	}
	return nil
}

type DrawWinner struct {
	Position   int
	TicketCode string
	Name       string
	Phone      string
	EntryID    uuid.UUID
}

type DrawRunInfo struct {
	EligibleEntries int
	EligibleTickets int
	Entropy         string
	EntropyHash     string
	RunAt           time.Time
}

func (r *DrawRepo) RunInfo(ctx context.Context, campaignID uuid.UUID) (*DrawRunInfo, error) {
	var info DrawRunInfo
	var entropy, digest []byte
	err := r.Pool.QueryRow(ctx, `SELECT eligible_entries,eligible_tickets,entropy,entropy_hash,run_at
		FROM draw_runs WHERE campaign_id=$1`, campaignID).Scan(&info.EligibleEntries,
		&info.EligibleTickets, &entropy, &digest, &info.RunAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	info.Entropy = base64.RawURLEncoding.EncodeToString(entropy)
	info.EntropyHash = hex.EncodeToString(digest)
	return &info, nil
}

type drawPoolTicket struct {
	ID      uuid.UUID
	EntryID uuid.UUID
	Code    string
	Name    string
	Phone   string
	Score   []byte
}

func (r *DrawRepo) Winners(ctx context.Context, campaignID uuid.UUID) ([]DrawWinner, error) {
	rows, err := r.Pool.Query(ctx, `SELECT w.position,t.ticket_code,e.name,e.phone,e.id
		FROM draw_winners w JOIN draw_runs run ON run.id=w.run_id
		JOIN draw_tickets t ON t.id=w.ticket_id JOIN draw_entries e ON e.id=w.entry_id
		WHERE run.campaign_id=$1 ORDER BY w.position`, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DrawWinner
	for rows.Next() {
		var w DrawWinner
		if err := rows.Scan(&w.Position, &w.TicketCode, &w.Name, &w.Phone, &w.EntryID); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// Run performs a reproducible cryptographic draw. Every active ticket is
// scored with HMAC-SHA256(random seed, ticket code); the lowest scores win,
// with at most one prize per entrant. The seed and its digest are retained so
// the exact ordering can be independently audited after the draw.
func (r *DrawRepo) Run(ctx context.Context, campaignID, adminID uuid.UUID) ([]DrawWinner, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var status string
	var winnerCount int
	if err := tx.QueryRow(ctx, `SELECT status,winner_count FROM draw_campaigns WHERE id=$1 FOR UPDATE`, campaignID).Scan(&status, &winnerCount); err != nil {
		return nil, err
	}
	if status != "closed" {
		return nil, ErrConflict
	}
	rows, err := tx.Query(ctx, `SELECT t.id,t.entry_id,t.ticket_code,e.name,e.phone
		FROM draw_tickets t JOIN draw_entries e ON e.id=t.entry_id
		WHERE t.campaign_id=$1 AND t.is_active AND e.status='qualified' FOR UPDATE`, campaignID)
	if err != nil {
		return nil, err
	}
	var pool []drawPoolTicket
	entries := map[uuid.UUID]bool{}
	for rows.Next() {
		var t drawPoolTicket
		if err := rows.Scan(&t.ID, &t.EntryID, &t.Code, &t.Name, &t.Phone); err != nil {
			rows.Close()
			return nil, err
		}
		pool = append(pool, t)
		entries[t.EntryID] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(pool) == 0 {
		return nil, ErrNotFound
	}
	seed := make([]byte, 32)
	if _, err := rand.Read(seed); err != nil {
		return nil, err
	}
	digest := sha256.Sum256(seed)
	for i := range pool {
		mac := hmac.New(sha256.New, seed)
		mac.Write([]byte(pool[i].Code))
		pool[i].Score = mac.Sum(nil)
	}
	sort.Slice(pool, func(i, j int) bool { return bytes.Compare(pool[i].Score, pool[j].Score) < 0 })
	if winnerCount > len(entries) {
		winnerCount = len(entries)
	}
	var runID uuid.UUID
	err = tx.QueryRow(ctx, `INSERT INTO draw_runs
		(campaign_id,eligible_entries,eligible_tickets,entropy,entropy_hash,run_by)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`, campaignID, len(entries), len(pool), seed, digest[:], adminID).Scan(&runID)
	if err != nil {
		return nil, err
	}
	seen := map[uuid.UUID]bool{}
	winners := make([]DrawWinner, 0, winnerCount)
	for _, ticket := range pool {
		if seen[ticket.EntryID] {
			continue
		}
		position := len(winners) + 1
		if _, err := tx.Exec(ctx, `INSERT INTO draw_winners
			(run_id,position,ticket_id,entry_id) VALUES ($1,$2,$3,$4)`,
			runID, position, ticket.ID, ticket.EntryID); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `UPDATE draw_entries SET status='winner',updated_at=now() WHERE id=$1`, ticket.EntryID); err != nil {
			return nil, err
		}
		seen[ticket.EntryID] = true
		winners = append(winners, DrawWinner{Position: position, TicketCode: ticket.Code,
			Name: ticket.Name, Phone: ticket.Phone, EntryID: ticket.EntryID})
		if len(winners) == winnerCount {
			break
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE draw_campaigns SET status='drawn',updated_at=now() WHERE id=$1`, campaignID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return winners, nil
}
