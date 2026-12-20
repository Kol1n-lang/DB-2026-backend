package repository

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	"MyStartApp/internal/domain"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type ArtistRepository struct {
	db      *sqlx.DB
	builder squirrel.StatementBuilderType
}

func NewArtistRepository(db *sqlx.DB) *ArtistRepository {
	return &ArtistRepository{
		db:      db,
		builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func (r *ArtistRepository) CheckArtistExists(ctx context.Context, userID uuid.UUID) (bool, error) {
	query, args, err := r.builder.
		Select("1").
		From("artists").
		Where(squirrel.Eq{"user_id": userID}).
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

func (r *ArtistRepository) CreateArtist(ctx context.Context, artist *domain.Artist) error {
	now := time.Now()
	artist.CreatedAt = now
	artist.UpdatedAt = now

	query, args, err := r.builder.
		Insert("artists").
		Columns("user_id", "avatar_file_id", "audio_file_id", "description", "created_at", "updated_at").
		Values(artist.UserID, artist.AvatarFileID, artist.AudioFileID, artist.Description, artist.CreatedAt, artist.UpdatedAt).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return err
	}

	err = r.db.QueryRowContext(ctx, query, args...).Scan(&artist.ID)
	return err
}

func (r *ArtistRepository) GetArtistByUserID(ctx context.Context, userID uuid.UUID) (*domain.Artist, error) {
	query, args, err := r.builder.
		Select("id", "user_id", "avatar_file_id", "audio_file_id", "description", "created_at", "updated_at").
		From("artists").
		Where(squirrel.Eq{"user_id": userID}).
		ToSql()
	if err != nil {
		return nil, err
	}

	var artist domain.Artist
	var avatarFileID, audioFileID, description sql.NullString

	err = r.db.QueryRowContext(ctx, query, args...).Scan(
		&artist.ID,
		&artist.UserID,
		&avatarFileID,
		&audioFileID,
		&description,
		&artist.CreatedAt,
		&artist.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("artist not found")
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

	return &artist, nil
}

func (r *ArtistRepository) UpdateArtist(ctx context.Context, artist *domain.Artist) error {
	artist.UpdatedAt = time.Now()

	query, args, err := r.builder.
		Update("artists").
		Set("avatar_file_id", artist.AvatarFileID).
		Set("audio_file_id", artist.AudioFileID).
		Set("description", artist.Description).
		Set("updated_at", artist.UpdatedAt).
		Where(squirrel.Eq{"user_id": artist.UserID}).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *ArtistRepository) AddArtistGenres(ctx context.Context, artistID uuid.UUID, genreIDs []uuid.UUID) error {
	if len(genreIDs) == 0 {
		return nil
	}

	query := r.builder.
		Insert("artist_genres").
		Columns("artist_id", "genre_id")

	for _, genreID := range genreIDs {
		query = query.Values(artistID, genreID)
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, sql, args...)
	return err
}

func (r *ArtistRepository) GetArtistGenres(ctx context.Context, artistID uuid.UUID) ([]domain.Genre, error) {
	query, args, err := r.builder.
		Select("g.id", "g.name").
		From("genres g").
		Join("artist_genres ag ON ag.genre_id = g.id").
		Where(squirrel.Eq{"ag.artist_id": artistID}).
		OrderBy("g.name").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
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

	return genres, nil
}

func (r *ArtistRepository) DeleteArtistGenres(ctx context.Context, artistID uuid.UUID) error {
	query, args, err := r.builder.
		Delete("artist_genres").
		Where(squirrel.Eq{"artist_id": artistID}).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	return err
}

func (r *ArtistRepository) GetArtistByID(ctx context.Context, artistID uuid.UUID) (*domain.Artist, error) {
	query, args, err := r.builder.
		Select("a.id", "a.user_id", "a.avatar_file_id", "a.audio_file_id", "a.description", "a.created_at", "a.updated_at", "u.nickname").
		From("artists a").
		Join("users u ON u.id = a.user_id").
		Where(squirrel.Eq{"a.id": artistID}).
		ToSql()
	if err != nil {
		return nil, err
	}

	var artist domain.Artist
	var avatarFileID, audioFileID, description sql.NullString
	var nickname string

	err = r.db.QueryRowContext(ctx, query, args...).Scan(
		&artist.ID,
		&artist.UserID,
		&avatarFileID,
		&audioFileID,
		&description,
		&artist.CreatedAt,
		&artist.UpdatedAt,
		&nickname,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("artist not found")
		}
		return nil, err
	}

	artist.Nickname = nickname

	if avatarFileID.Valid {
		artist.AvatarFileID = &avatarFileID.String
	}
	if audioFileID.Valid {
		artist.AudioFileID = &audioFileID.String
	}
	if description.Valid {
		artist.Description = &description.String
	}

	return &artist, nil
}

func (r *ArtistRepository) DeleteArtist(ctx context.Context, userID uuid.UUID) error {
	query, args, err := r.builder.
		Delete("artists").
		Where(squirrel.Eq{"user_id": userID}).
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
		return errors.New("artist not found")
	}

	return nil
}

func (r *ArtistRepository) GetArtistsForDiscovery(ctx context.Context, viewerUserID uuid.UUID, limit int) ([]*domain.Artist, error) {
	query := `
        SELECT a.id, a.user_id, a.avatar_file_id, a.audio_file_id, a.description, a.created_at, a.updated_at, u.nickname
        FROM artists a
        JOIN users u ON u.id = a.user_id
        WHERE a.user_id != $1
        AND a.id NOT IN (
            SELECT viewed_artist_id 
            FROM artist_views 
            WHERE viewer_user_id = $1
        )
        ORDER BY RANDOM()
        LIMIT $2
    `

	rows, err := r.db.QueryContext(ctx, query, viewerUserID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var artists []*domain.Artist
	for rows.Next() {
		var artist domain.Artist
		var avatarFileID, audioFileID, description sql.NullString
		var nickname string

		err = rows.Scan(
			&artist.ID,
			&artist.UserID,
			&avatarFileID,
			&audioFileID,
			&description,
			&artist.CreatedAt,
			&artist.UpdatedAt,
			&nickname,
		)
		if err != nil {
			return nil, err
		}

		artist.Nickname = nickname

		if avatarFileID.Valid {
			artist.AvatarFileID = &avatarFileID.String
		}
		if audioFileID.Valid {
			artist.AudioFileID = &audioFileID.String
		}
		if description.Valid {
			artist.Description = &description.String
		}

		artists = append(artists, &artist)
	}

	return artists, nil
}

// AddArtistView - добавляет действие (лайк/скип) от пользователя к артисту
func (r *ArtistRepository) AddArtistView(ctx context.Context, viewerUserID, viewedArtistID uuid.UUID, action string) error {
	query, args, err := r.builder.
		Insert("artist_views").
		Columns("viewer_user_id", "viewed_artist_id", "action").
		Values(viewerUserID, viewedArtistID, action).
		Suffix("ON CONFLICT (viewer_user_id, viewed_artist_id) DO UPDATE SET action = EXCLUDED.action").
		ToSql()
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, query, args...)
	return err
}

// GetLikedArtists - получает артистов, которых лайкнул пользователь
func (r *ArtistRepository) GetLikedArtists(ctx context.Context, viewerUserID uuid.UUID) ([]*domain.Artist, error) {
	query, args, err := r.builder.
		Select("a.id", "a.user_id", "a.avatar_file_id", "a.audio_file_id", "a.description", "a.created_at", "a.updated_at", "u.nickname").
		From("artists a").
		Join("users u ON u.id = a.user_id").
		Join("artist_views av ON av.viewed_artist_id = a.id").
		Where(squirrel.Eq{"av.viewer_user_id": viewerUserID}).
		Where(squirrel.Eq{"av.action": "LIKE"}).
		OrderBy("av.created_at DESC").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var artists []*domain.Artist
	for rows.Next() {
		var artist domain.Artist
		var avatarFileID, audioFileID, description sql.NullString
		var nickname string

		err = rows.Scan(
			&artist.ID,
			&artist.UserID,
			&avatarFileID,
			&audioFileID,
			&description,
			&artist.CreatedAt,
			&artist.UpdatedAt,
			&nickname,
		)
		if err != nil {
			return nil, err
		}

		artist.Nickname = nickname

		if avatarFileID.Valid {
			artist.AvatarFileID = &avatarFileID.String
		}
		if audioFileID.Valid {
			artist.AudioFileID = &audioFileID.String
		}
		if description.Valid {
			artist.Description = &description.String
		}

		artists = append(artists, &artist)
	}

	return artists, nil
}

func (r *ArtistRepository) GetWhoLikedMe(ctx context.Context, myArtistID uuid.UUID) ([]*domain.User, error) {
	query := `
        SELECT u.id, u.nickname, u.created_at, u.updated_at
        FROM users u
        JOIN artist_views av ON av.viewer_user_id = u.id
        WHERE av.viewed_artist_id = $1
        AND av.action = 'LIKE'
        ORDER BY av.created_at DESC
    `

	rows, err := r.db.QueryContext(ctx, query, myArtistID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		var user domain.User
		err = rows.Scan(
			&user.ID,
			&user.Nickname,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, &user)
	}

	return users, nil
}

func (r *ArtistRepository) GetAllGenres(ctx context.Context) ([]domain.Genre, error) {
	query, args, err := r.builder.
		Select("id", "name").
		From("genres").
		OrderBy("name").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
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

	return genres, nil
}

func (r *ArtistRepository) RemoveArtistLike(ctx context.Context, viewerUserID, viewedArtistID uuid.UUID) error {

	query, args, err := r.builder.
		Delete("artist_views").
		Where(squirrel.Eq{
			"viewer_user_id":   viewerUserID,
			"viewed_artist_id": viewedArtistID,
			"action":           "LIKE",
		}).
		ToSql()
	if err != nil {
		return err
	}
	log.Println("viewer:", viewerUserID)
	log.Println("artist:", viewedArtistID)
	log.Println("args:", args)
	_, err = r.db.ExecContext(ctx, query, args...)
	return err
}
