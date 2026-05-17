package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/repository/postgres"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
	"github.com/shopspring/decimal"
)

// PaymentRepository persists payments.
type PaymentRepository struct {
	db *postgres.DB
}

func NewPaymentRepository(db *postgres.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(ctx context.Context, p *domain.Payment) (*domain.Payment, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	const q = `
		INSERT INTO payments (user_id, vehicle_id, reference_id, payment_type, amount, currency, status, payhere_order_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, user_id, vehicle_id, reference_id, payment_type, amount, currency, status,
		          payhere_order_id, payhere_payment_id, created_at, paid_at
	`
	return scanPayment(r.db.Pool.QueryRow(ctx, q,
		p.UserID, p.VehicleID, p.ReferenceID, p.PaymentType, p.Amount, p.Currency, p.Status, p.PayHereOrderID,
	))
}

func (r *PaymentRepository) GetByOrderID(ctx context.Context, orderID string) (*domain.Payment, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	const q = `
		SELECT id, user_id, vehicle_id, reference_id, payment_type, amount, currency, status,
		       payhere_order_id, payhere_payment_id, created_at, paid_at
		FROM payments WHERE payhere_order_id = $1
	`
	return scanPayment(r.db.Pool.QueryRow(ctx, q, orderID))
}

func (r *PaymentRepository) GetByIDForUpdate(ctx context.Context, tx pgx.Tx, orderID string) (*domain.Payment, error) {
	const q = `
		SELECT id, user_id, vehicle_id, reference_id, payment_type, amount, currency, status,
		       payhere_order_id, payhere_payment_id, created_at, paid_at
		FROM payments WHERE payhere_order_id = $1 FOR UPDATE
	`
	return scanPayment(tx.QueryRow(ctx, q, orderID))
}

func (r *PaymentRepository) MarkSuccess(ctx context.Context, tx pgx.Tx, paymentID uuid.UUID, payherePaymentID string, raw json.RawMessage) error {
	_, err := tx.Exec(ctx, `
		UPDATE payments
		SET status=$2, payhere_payment_id=$3, raw_payload=$4, paid_at=NOW()
		WHERE id=$1 AND payhere_payment_id IS NULL`,
		paymentID, domain.PaymentStatusSuccess, payherePaymentID, raw)
	return err
}

func (r *PaymentRepository) PaymentIDExists(ctx context.Context, payherePaymentID string) (bool, error) {
	if err := requireDB(r.db); err != nil {
		return false, err
	}
	var exists bool
	err := r.db.Pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM payments WHERE payhere_payment_id = $1)`, payherePaymentID,
	).Scan(&exists)
	return exists, err
}

func (r *PaymentRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	return r.db.Pool.Begin(ctx)
}

func scanPayment(row pgx.Row) (*domain.Payment, error) {
	var p domain.Payment
	err := row.Scan(
		&p.ID, &p.UserID, &p.VehicleID, &p.ReferenceID, &p.PaymentType, &p.Amount, &p.Currency, &p.Status,
		&p.PayHereOrderID, &p.PayHerePaymentID, &p.CreatedAt, &p.PaidAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.NotFound("payment not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan payment: %w", err)
	}
	return &p, nil
}

// FormatAmount formats decimal for PayHere (two decimal places).
func FormatAmount(amount decimal.Decimal) string {
	return amount.StringFixed(2)
}
