package repository

import (
	"context"
	"database/sql"
	"errors"

	"MyStartApp/internal/domain"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type PlanRepository struct {
	db      *sqlx.DB
	builder squirrel.StatementBuilderType
}

func NewPlanRepository(db *sqlx.DB) *PlanRepository {
	return &PlanRepository{
		db:      db,
		builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func (r *PlanRepository) GetPlanByID(ctx context.Context, id uuid.UUID) (*domain.NewsPlan, error) {
	query, args, err := r.builder.
		Select("id", "name", "duration_days", "price_cents").
		From("news_plans").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, err
	}

	var plan domain.NewsPlan
	err = r.db.QueryRowContext(ctx, query, args...).Scan(
		&plan.ID,
		&plan.Name,
		&plan.DurationDays,
		&plan.PriceCents,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("plan not found")
		}
		return nil, err
	}

	return &plan, nil
}

func (r *PlanRepository) GetAllPlans(ctx context.Context) ([]domain.NewsPlan, error) {
	query, args, err := r.builder.
		Select("id", "name", "duration_days", "price_cents").
		From("news_plans").
		OrderBy("price_cents").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plans []domain.NewsPlan
	for rows.Next() {
		var plan domain.NewsPlan
		if err := rows.Scan(&plan.ID, &plan.Name, &plan.DurationDays, &plan.PriceCents); err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}

	return plans, nil
}
