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

type NewsRepository struct {
	db      *sqlx.DB
	builder squirrel.StatementBuilderType
}

func NewNewsRepository(db *sqlx.DB) *NewsRepository {
	return &NewsRepository{
		db:      db,
		builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func (r *NewsRepository) CreateNews(ctx context.Context, news *domain.News) error {
	now := time.Now()
	news.ID = uuid.New()
	news.CreatedAt = now
	news.UpdatedAt = now
	news.Status = domain.NewsStatusDraft

	query, args, err := r.builder.
		Insert("news").
		Columns("id", "artist_id", "title", "content", "image_file_id", "audio_file_id", "status", "created_at", "updated_at").
		Values(news.ID, news.ArtistID, news.Title, news.Content, news.ImageFileID, news.AudioFileID, news.Status, news.CreatedAt, news.UpdatedAt).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *NewsRepository) GetNewsByID(ctx context.Context, newsID uuid.UUID) (*domain.News, error) {
	query, args, err := r.builder.
		Select("id", "artist_id", "title", "content", "image_file_id", "audio_file_id", "status", "published_at", "expires_at", "created_at", "updated_at").
		From("news").
		Where(squirrel.Eq{"id": newsID}).
		ToSql()
	if err != nil {
		return nil, err
	}

	var news domain.News
	var imageFileID, audioFileID sql.NullString
	var publishedAt, expiresAt sql.NullTime

	err = r.db.QueryRowContext(ctx, query, args...).Scan(
		&news.ID,
		&news.ArtistID,
		&news.Title,
		&news.Content,
		&imageFileID,
		&audioFileID,
		&news.Status,
		&publishedAt,
		&expiresAt,
		&news.CreatedAt,
		&news.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("news not found")
		}
		return nil, err
	}

	if imageFileID.Valid {
		news.ImageFileID = &imageFileID.String
	}
	if audioFileID.Valid {
		news.AudioFileID = &audioFileID.String
	}
	if publishedAt.Valid {
		news.PublishedAt = &publishedAt.Time
	}
	if expiresAt.Valid {
		news.ExpiresAt = &expiresAt.Time
	}

	return &news, nil
}

func (r *NewsRepository) UpdateNews(ctx context.Context, news *domain.News) error {
	news.UpdatedAt = time.Now()

	query, args, err := r.builder.
		Update("news").
		Set("title", news.Title).
		Set("content", news.Content).
		Set("image_file_id", news.ImageFileID).
		Set("audio_file_id", news.AudioFileID).
		Set("updated_at", news.UpdatedAt).
		Where(squirrel.Eq{"id": news.ID}).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *NewsRepository) DeleteNews(ctx context.Context, newsID uuid.UUID) error {
	query, args, err := r.builder.
		Delete("news").
		Where(squirrel.Eq{"id": newsID}).
		ToSql()
	if err != nil {
		return err
	}

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("news not found")
	}

	return nil
}

func (r *NewsRepository) GetPublishedNews(ctx context.Context, limit, offset int) ([]*domain.News, int, error) {
	countQuery, countArgs, err := r.builder.
		Select("COUNT(*)").
		From("news").
		Where(squirrel.Eq{"status": domain.NewsStatusPublished}).
		Where(squirrel.Or{
			squirrel.Expr("expires_at IS NULL"),
			squirrel.Expr("expires_at > NOW()"),
		}).
		ToSql()
	if err != nil {
		return nil, 0, err
	}

	var total int
	err = r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query, args, err := r.builder.
		Select("id", "artist_id", "title", "content", "image_file_id", "audio_file_id", "status", "published_at", "expires_at", "created_at", "updated_at").
		From("news").
		Where(squirrel.Eq{"status": domain.NewsStatusPublished}).
		Where(squirrel.Or{
			squirrel.Expr("expires_at IS NULL"),
			squirrel.Expr("expires_at > NOW()"),
		}).
		OrderBy("published_at DESC").
		Limit(uint64(limit)).
		Offset(uint64(offset)).
		ToSql()
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var newsList []*domain.News
	for rows.Next() {
		var news domain.News
		var imageFileID, audioFileID sql.NullString
		var publishedAt, expiresAt sql.NullTime

		err = rows.Scan(
			&news.ID,
			&news.ArtistID,
			&news.Title,
			&news.Content,
			&imageFileID,
			&audioFileID,
			&news.Status,
			&publishedAt,
			&expiresAt,
			&news.CreatedAt,
			&news.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if imageFileID.Valid {
			news.ImageFileID = &imageFileID.String
		}
		if audioFileID.Valid {
			news.AudioFileID = &audioFileID.String
		}
		if publishedAt.Valid {
			news.PublishedAt = &publishedAt.Time
		}
		if expiresAt.Valid {
			news.ExpiresAt = &expiresAt.Time
		}

		newsList = append(newsList, &news)
	}

	return newsList, total, nil
}

func (r *NewsRepository) GetNewsByArtistID(ctx context.Context, artistID uuid.UUID, limit, offset int) ([]*domain.News, int, error) {
	countQuery, countArgs, err := r.builder.
		Select("COUNT(*)").
		From("news").
		Where(squirrel.Eq{"artist_id": artistID}).
		ToSql()
	if err != nil {
		return nil, 0, err
	}

	var total int
	err = r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query, args, err := r.builder.
		Select("id", "artist_id", "title", "content", "image_file_id", "audio_file_id", "status", "published_at", "expires_at", "created_at", "updated_at").
		From("news").
		Where(squirrel.Eq{"artist_id": artistID}).
		OrderBy("created_at DESC").
		Limit(uint64(limit)).
		Offset(uint64(offset)).
		ToSql()
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var newsList []*domain.News
	for rows.Next() {
		var news domain.News
		var imageFileID, audioFileID sql.NullString
		var publishedAt, expiresAt sql.NullTime

		err = rows.Scan(
			&news.ID,
			&news.ArtistID,
			&news.Title,
			&news.Content,
			&imageFileID,
			&audioFileID,
			&news.Status,
			&publishedAt,
			&expiresAt,
			&news.CreatedAt,
			&news.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if imageFileID.Valid {
			news.ImageFileID = &imageFileID.String
		}
		if audioFileID.Valid {
			news.AudioFileID = &audioFileID.String
		}
		if publishedAt.Valid {
			news.PublishedAt = &publishedAt.Time
		}
		if expiresAt.Valid {
			news.ExpiresAt = &expiresAt.Time
		}

		newsList = append(newsList, &news)
	}

	return newsList, total, nil
}

func (r *NewsRepository) PublishNews(ctx context.Context, newsID uuid.UUID) error {
	now := time.Now()

	query, args, err := r.builder.
		Update("news").
		Set("status", domain.NewsStatusPublished).
		Set("published_at", now).
		Set("updated_at", now).
		Where(squirrel.Eq{"id": newsID}).
		ToSql()
	if err != nil {
		return err
	}

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("news not found")
	}

	return nil
}

func (r *NewsRepository) UpdateNewsStatusWithExpiry(ctx context.Context, newsID uuid.UUID, status domain.NewsStatus, publishedAt, expiresAt *time.Time) error {
	query, args, err := r.builder.
		Update("news").
		Set("status", status).
		Set("published_at", publishedAt).
		Set("expires_at", expiresAt).
		Set("updated_at", time.Now()).
		Where(squirrel.Eq{"id": newsID}).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	return err
}
