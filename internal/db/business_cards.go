package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type BusinessCard struct {
	Number           int
	MerchantCode     string
	MerchantName     string
	PrintedAt        *time.Time
	ExhibitorName    string
	Assigned         bool
	Salutation       string
	Headline         string
	BodyCopy         string
	InstructionOne   string
	InstructionTwo   string
	InstructionThree string
	FooterCopy       string
}

type BusinessCardCounts struct {
	Total, Available, Assigned, Printed int
}

type BusinessCardRepo struct{ Pool *pgxpool.Pool }

func NewBusinessCardRepo(p *pgxpool.Pool) *BusinessCardRepo { return &BusinessCardRepo{Pool: p} }

func (r *BusinessCardRepo) NextNumber(ctx context.Context) (int, error) {
	var number int
	err := r.Pool.QueryRow(ctx, `SELECT COALESCE(MAX(number) + 1, 50001) FROM yoinfo_business_cards`).Scan(&number)
	return number, err
}

func (r *BusinessCardRepo) Generate(ctx context.Context, start, count int) error {
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO yoinfo_business_cards (number, merchant_code, salutation, body_copy)
		SELECT n, '50', E'Mushyitsi Mwiza,\nMurakaza Neza',
		       'Sikana QR Code kugira ngo ubone aho watubonera, utange aho twakubonera, usabe ibiciro, ubone katalogi yacu, ufate rendezvous, kandi dukomeze kuvugana na nyuma ya Expo.'
		FROM generate_series($1::integer, $1::integer + $2::integer - 1) AS n
		ON CONFLICT (number) DO UPDATE SET merchant_code = CASE
			WHEN yoinfo_business_cards.merchant_code = '' THEN '50'
			ELSE yoinfo_business_cards.merchant_code END`, start, count)
	return err
}

func (r *BusinessCardRepo) Save(ctx context.Context, card BusinessCard) error {
	_, err := r.Pool.Exec(ctx, `UPDATE yoinfo_business_cards
		SET merchant_code=$2, merchant_name=$3, salutation=$4, headline=$5, body_copy=$6,
		    instruction_one=$7, instruction_two=$8, instruction_three=$9, footer_copy=$10, updated_at=now()
		WHERE number=$1`, card.Number, card.MerchantCode, card.MerchantName, card.Salutation, card.Headline,
		card.BodyCopy, card.InstructionOne, card.InstructionTwo, card.InstructionThree, card.FooterCopy)
	return err
}

func (r *BusinessCardRepo) MarkPrinted(ctx context.Context, numbers []int) error {
	_, err := r.Pool.Exec(ctx, `UPDATE yoinfo_business_cards SET printed_at=now(), updated_at=now() WHERE number=ANY($1)`, numbers)
	return err
}

func (r *BusinessCardRepo) One(ctx context.Context, number int) (BusinessCard, error) {
	var c BusinessCard
	err := r.Pool.QueryRow(ctx, `SELECT c.number, c.merchant_code, c.merchant_name, c.printed_at,
		COALESCE(e.name,''), e.id IS NOT NULL, c.salutation, c.headline, c.body_copy,
		c.instruction_one, c.instruction_two, c.instruction_three, c.footer_copy
		FROM yoinfo_business_cards c LEFT JOIN exhibitors e ON e.yoinfo_business_number=c.number
		WHERE c.number=$1`, number).Scan(&c.Number, &c.MerchantCode, &c.MerchantName, &c.PrintedAt, &c.ExhibitorName, &c.Assigned,
		&c.Salutation, &c.Headline, &c.BodyCopy, &c.InstructionOne, &c.InstructionTwo, &c.InstructionThree, &c.FooterCopy)
	return c, err
}

func (r *BusinessCardRepo) Range(ctx context.Context, start, count int) ([]BusinessCard, error) {
	rows, err := r.Pool.Query(ctx, `SELECT c.number, c.merchant_code, c.merchant_name, c.printed_at,
		COALESCE(e.name,''), e.id IS NOT NULL, c.salutation, c.headline, c.body_copy,
		c.instruction_one, c.instruction_two, c.instruction_three, c.footer_copy
		FROM yoinfo_business_cards c LEFT JOIN exhibitors e ON e.yoinfo_business_number=c.number
		WHERE c.number BETWEEN $1::integer AND $1::integer + $2::integer - 1 ORDER BY c.number`, start, count)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BusinessCard
	for rows.Next() {
		var c BusinessCard
		if err := rows.Scan(&c.Number, &c.MerchantCode, &c.MerchantName, &c.PrintedAt, &c.ExhibitorName, &c.Assigned,
			&c.Salutation, &c.Headline, &c.BodyCopy, &c.InstructionOne, &c.InstructionTwo, &c.InstructionThree, &c.FooterCopy); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *BusinessCardRepo) List(ctx context.Context, limit int) ([]BusinessCard, BusinessCardCounts, error) {
	rows, err := r.Range(ctx, 50001, limit)
	if err != nil {
		return nil, BusinessCardCounts{}, err
	}
	var counts BusinessCardCounts
	err = r.Pool.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE e.id IS NULL),
		COUNT(*) FILTER (WHERE e.id IS NOT NULL), COUNT(*) FILTER (WHERE c.printed_at IS NOT NULL)
		FROM yoinfo_business_cards c LEFT JOIN exhibitors e ON e.yoinfo_business_number=c.number`).Scan(
		&counts.Total, &counts.Available, &counts.Assigned, &counts.Printed)
	return rows, counts, err
}
