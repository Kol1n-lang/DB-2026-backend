package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID
	Nickname     string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Artist struct {
	ID           uuid.UUID
	Nickname     string
	UserID       uuid.UUID
	AvatarFileID *string
	AudioFileID  *string
	Description  *string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Genre struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type ArtistGenre struct {
	ArtistID uuid.UUID
	GenreID  uuid.UUID
}

type UserWithProfile struct {
	User
	Artist *ArtistProfile `json:"artist,omitempty"`
}

type ArtistProfile struct {
	ID          uuid.UUID `json:"id"`
	AvatarURL   *string   `json:"avatar_url,omitempty"`
	AudioURL    *string   `json:"audio_url,omitempty"`
	Description *string   `json:"description,omitempty"`
	Genres      []Genre   `json:"genres,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ArtistViewAction string

const (
	ArtistViewActionLike ArtistViewAction = "LIKE"
	ArtistViewActionSkip ArtistViewAction = "SKIP"
)

type ArtistView struct {
	ID             uuid.UUID
	ViewerArtistID uuid.UUID
	ViewedArtistID uuid.UUID
	Action         ArtistViewAction
	CreatedAt      time.Time
}

type NewsStatus string

const (
	NewsStatusDraft          NewsStatus = "DRAFT"
	NewsStatusPendingPayment NewsStatus = "PENDING_PAYMENT"
	NewsStatusPublished      NewsStatus = "PUBLISHED"
	NewsStatusExpired        NewsStatus = "EXPIRED"
)

type News struct {
	ID          uuid.UUID  `json:"id"`
	ArtistID    uuid.UUID  `json:"artist_id"`
	Title       string     `json:"title"`
	Content     string     `json:"content"`
	ImageFileID *string    `json:"image_file_id,omitempty"`
	AudioFileID *string    `json:"audio_file_id,omitempty"`
	Status      NewsStatus `json:"status"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
type PaymentStatus string

const (
	PaymentStatusPending  PaymentStatus = "PENDING"
	PaymentStatusPaid     PaymentStatus = "PAID"
	PaymentStatusFailed   PaymentStatus = "FAILED"
	PaymentStatusRefunded PaymentStatus = "REFUNDED"
)

type Payment struct {
	ID                uuid.UUID
	InvoiceID         int64
	NewsID            uuid.UUID
	UserID            uuid.UUID
	PlanID            uuid.UUID
	Amount            int
	Status            PaymentStatus
	ExternalPaymentID *string
	PaymentURL        *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type NewsPlan struct {
	ID           uuid.UUID
	Name         string
	DurationDays int
	PriceCents   int
}

type NewsPromotion struct {
	ID        uuid.UUID
	NewsID    uuid.UUID
	PlanID    uuid.UUID
	PaymentID uuid.UUID
	StartsAt  *time.Time
	EndsAt    *time.Time
	CreatedAt time.Time
}
