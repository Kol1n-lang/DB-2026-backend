package payment

import "github.com/google/uuid"

type PlanOutput struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	DurationDays int       `json:"duration_days"`
	PriceCents   int       `json:"price_cents"`
	PriceRubles  float64   `json:"price_rubles"`
}
