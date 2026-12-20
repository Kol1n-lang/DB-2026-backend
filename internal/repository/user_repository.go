package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"MyStartApp/internal/domain"
	"MyStartApp/internal/infrastructure/config"
)

type UserRepository struct {
	db      *sqlx.DB
	cfg     *config.Config
	builder squirrel.StatementBuilderType
}

func NewUserRepository(db *sqlx.DB, cfg *config.Config) *UserRepository {
	return &UserRepository{
		db:      db,
		cfg:     cfg,
		builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func (r *UserRepository) CheckUserAlreadyExists(ctx context.Context, nickname string) (bool, error) {
	query, args, err := r.builder.
		Select("1").
		From("users").
		Where(squirrel.Eq{"nickname": nickname}).
		Limit(1).
		ToSql()
	if err != nil {
		return false, err
	}

	var exists int
	err = r.db.QueryRowContext(ctx, query, args...).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (r *UserRepository) CreateUser(ctx context.Context, user *domain.User) error {
	now := time.Now()
	user.ID = uuid.New()
	user.CreatedAt = now
	user.UpdatedAt = now

	query, args, err := r.builder.
		Insert("users").
		Columns("id", "nickname", "password_hash", "created_at", "updated_at").
		Values(user.ID, user.Nickname, user.PasswordHash, user.CreatedAt, user.UpdatedAt).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return errors.New("user already exists")
		}
		return err
	}

	return nil
}

func (r *UserRepository) GetPasswordHashByNickname(ctx context.Context, nickname string) (string, *domain.User, error) {
	query, args, err := r.builder.
		Select("id", "nickname", "password_hash", "created_at", "updated_at").
		From("users").
		Where(squirrel.Eq{"nickname": nickname}).
		ToSql()
	if err != nil {
		return "", nil, err
	}

	var user domain.User
	err = r.db.QueryRowContext(ctx, query, args...).Scan(
		&user.ID,
		&user.Nickname,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil, errors.New("user not found")
		}
		return "", nil, err
	}

	return user.PasswordHash, &user, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, userID uuid.UUID) (*domain.UserWithProfile, error) {
	defaultAvatarURL := "https://storage.yandexcloud.net/mysoundcloudbacket/photos/defaultphoto.jpeg"

	userQuery, userArgs, err := r.builder.
		Select("id", "nickname", "created_at", "updated_at").
		From("users").
		Where(squirrel.Eq{"id": userID}).
		ToSql()
	if err != nil {
		return nil, err
	}

	var user domain.User
	err = r.db.QueryRowContext(ctx, userQuery, userArgs...).Scan(
		&user.ID,
		&user.Nickname,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	result := &domain.UserWithProfile{User: user}

	artistQuery, artistArgs, err := r.builder.
		Select("id", "avatar_file_id", "audio_file_id", "description", "created_at", "updated_at").
		From("artists").
		Where(squirrel.Eq{"user_id": userID}).
		ToSql()
	if err != nil {
		return result, nil
	}

	var artist domain.Artist
	var avatarFileID, audioFileID, description sql.NullString

	err = r.db.QueryRowContext(ctx, artistQuery, artistArgs...).Scan(
		&artist.ID,
		&avatarFileID,
		&audioFileID,
		&description,
		&artist.CreatedAt,
		&artist.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return result, nil
		}
		return nil, err
	}

	if avatarFileID.Valid {
		artist.AvatarFileID = &avatarFileID.String
	}
	if audioFileID.Valid {
		artist.AudioFileID = &audioFileID.String
	}
	if description.Valid {
		artist.Description = &description.String
	}

	genresQuery, genresArgs, err := r.builder.
		Select("g.id", "g.name").
		From("genres g").
		Join("artist_genres ag ON ag.genre_id = g.id").
		Where(squirrel.Eq{"ag.artist_id": artist.ID}).
		OrderBy("g.name").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, genresQuery, genresArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var genres []domain.Genre
	for rows.Next() {
		var genre domain.Genre
		if err := rows.Scan(&genre.ID, &genre.Name); err != nil {
			return nil, err
		}
		genres = append(genres, genre)
	}

	artistProfile := &domain.ArtistProfile{
		ID:          artist.ID,
		Description: artist.Description,
		Genres:      genres,
		CreatedAt:   artist.CreatedAt,
		UpdatedAt:   artist.UpdatedAt,
	}

	if artist.AvatarFileID != nil && *artist.AvatarFileID != "" {
		avatarURL := fmt.Sprintf("%s/%s/%s", r.cfg.S3.S3Endpoint, r.cfg.S3.BucketName, *artist.AvatarFileID)
		artistProfile.AvatarURL = &avatarURL
	} else {
		artistProfile.AvatarURL = &defaultAvatarURL
	}

	if artist.AudioFileID != nil && *artist.AudioFileID != "" {
		audioURL := fmt.Sprintf("%s/%s/%s", r.cfg.S3.S3Endpoint, r.cfg.S3.BucketName, *artist.AudioFileID)
		artistProfile.AudioURL = &audioURL
	}

	result.Artist = artistProfile
	return result, nil
}

func (r *UserRepository) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	query, args, err := r.builder.
		Delete("users").
		Where(squirrel.Eq{"id": userID}).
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
		return errors.New("user not found")
	}

	return nil
}
