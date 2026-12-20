package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"MyStartApp/internal/domain"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type PaymentRepository struct {
	db      *sqlx.DB
	builder squirrel.StatementBuilderType
}

func NewPaymentRepository(db *sqlx.DB) *PaymentRepository {
	return &PaymentRepository{
		db:      db,
		builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func (r *PaymentRepository) CreatePayment(ctx context.Context, payment *domain.Payment) error {
	now := time.Now()
	payment.ID = uuid.New()
	payment.CreatedAt = now
	payment.UpdatedAt = now

	query, args, err := r.builder.
		Insert("payments").
		Columns("id", "news_id", "user_id", "plan_id", "amount", "status", "created_at", "updated_at").
		Values(payment.ID, payment.NewsID, payment.UserID, payment.PlanID, payment.Amount, payment.Status, payment.CreatedAt, payment.UpdatedAt).
		Suffix("RETURNING invoice_id").
		ToSql()
	if err != nil {
		return err
	}

	err = r.db.QueryRowContext(ctx, query, args...).Scan(&payment.InvoiceID)
	return err
}

func (r *PaymentRepository) UpdatePayment(ctx context.Context, payment *domain.Payment) error {
	payment.UpdatedAt = time.Now()

	query, args, err := r.builder.
		Update("payments").
		Set("status", payment.Status).
		Set("external_payment_id", payment.ExternalPaymentID).
		Set("payment_url", payment.PaymentURL).
		Set("updated_at", payment.UpdatedAt).
		Where(squirrel.Eq{"id": payment.ID}).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *PaymentRepository) GetPaymentByID(ctx context.Context, id uuid.UUID) (*domain.Payment, error) {
	query, args, err := r.builder.
		Select("id", "news_id", "user_id", "plan_id", "amount", "status", "external_payment_id", "payment_url", "created_at", "updated_at").
		From("payments").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, err
	}

	var payment domain.Payment
	var externalPaymentID, paymentURL sql.NullString

	err = r.db.QueryRowContext(ctx, query, args...).Scan(
		&payment.ID,
		&payment.NewsID,
		&payment.UserID,
		&payment.PlanID,
		&payment.Amount,
		&payment.Status,
		&externalPaymentID,
		&paymentURL,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}

	if externalPaymentID.Valid {
		payment.ExternalPaymentID = &externalPaymentID.String
	}
	if paymentURL.Valid {
		payment.PaymentURL = &paymentURL.String
	}

	return &payment, nil
}

func (r *PaymentRepository) GetPaymentByNewsID(ctx context.Context, newsID uuid.UUID) (*domain.Payment, error) {
	query, args, err := r.builder.
		Select("id", "news_id", "user_id", "plan_id", "amount", "status", "external_payment_id", "payment_url", "created_at", "updated_at").
		From("payments").
		Where(squirrel.Eq{"news_id": newsID}).
		ToSql()
	if err != nil {
		return nil, err
	}

	var payment domain.Payment
	var externalPaymentID, paymentURL sql.NullString

	err = r.db.QueryRowContext(ctx, query, args...).Scan(
		&payment.ID,
		&payment.NewsID,
		&payment.UserID,
		&payment.PlanID,
		&payment.Amount,
		&payment.Status,
		&externalPaymentID,
		&paymentURL,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}

	if externalPaymentID.Valid {
		payment.ExternalPaymentID = &externalPaymentID.String
	}
	if paymentURL.Valid {
		payment.PaymentURL = &paymentURL.String
	}

	return &payment, nil
}

func (r *PaymentRepository) GetPaymentByInvoiceID(ctx context.Context, invoiceID int64) (*domain.Payment, error) {
	query, args, err := r.builder.
		Select("id", "invoice_id", "news_id", "user_id", "plan_id", "amount", "status", "external_payment_id", "payment_url", "created_at", "updated_at").
		From("payments").
		Where(squirrel.Eq{"invoice_id": invoiceID}).
		ToSql()
	if err != nil {
		return nil, err
	}

	var payment domain.Payment
	var externalPaymentID, paymentURL sql.NullString

	err = r.db.QueryRowContext(ctx, query, args...).Scan(
		&payment.ID,
		&payment.InvoiceID,
		&payment.NewsID,
		&payment.UserID,
		&payment.PlanID,
		&payment.Amount,
		&payment.Status,
		&externalPaymentID,
		&paymentURL,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}

	if externalPaymentID.Valid {
		payment.ExternalPaymentID = &externalPaymentID.String
	}
	if paymentURL.Valid {
		payment.PaymentURL = &paymentURL.String
	}

	return &payment, nil
}
