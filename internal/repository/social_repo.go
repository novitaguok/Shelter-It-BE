package repository

import (
	"context"
	"errors"
	"fmt"
	"shelter-it-be/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresSocialRepository struct {
	db *pgxpool.Pool
}

func NewSocialRepository(db *pgxpool.Pool) SocialRepository {
	return &PostgresSocialRepository{db: db}
}

func (r *PostgresSocialRepository) UpsertUser(
	ctx context.Context, userID uuid.UUID, req *domain.SyncUserRequest,
) (*domain.UserProfile, error) {
	query := `
		INSERT INTO users (id, email, username, full_name, role, title, avatar_url, location) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, 
		CASE WHEN $8::float8 IS NOT NULL AND $9::float8 IS NOT NULL 
		THEN ST_SetSRID(ST_MakePoint($8, $9), 4326) ::geography ELSE NULL END)
		ON CONFLICT (id) DO UPDATE SET
			email = EXCLUDED.email,		
			username = EXCLUDED.username,
			full_name = EXCLUDED.full_name,
			role = EXCLUDED.role,
			title = EXCLUDED.title,
			avatar_url = coalesce(EXCLUDED.avatar_url, users.avatar_url),
			location = coalesce(EXCLUDED.location, users.location),
			updated_at = NOW()
		RETURNING 
		    id, email, username, full_name, role, title, avatar_url, is_verified, followers_count, following_count, 
		    pets_count, created_at
	`

	var profile domain.UserProfile
	err := r.db.QueryRow(ctx, query, userID, req.Email, req.Username, req.FullName, req.Role, req.Title, req.AvatarURL,
		req.Longitude, req.Latitude).Scan(&profile.ID, &profile.Email, &profile.Username, &profile.FullName,
		&profile.Role, &profile.Title, &profile.AvatarURL, &profile.IsVerified, &profile.FollowersCount,
		&profile.FollowingCount, &profile.PetsCount, &profile.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert user failed: %w", err)
	}

	return &profile, nil
}

func (r *PostgresSocialRepository) GetUserByID(
	ctx context.Context, targetID uuid.UUID, viewerID *uuid.UUID,
) (*domain.UserProfile, error) {
	query := `
		SELECT id, email, username, full_name, role, title, avatar_url, is_verified,
		CASE WHEN $2::uuid IS NOT NULL 
		THEN EXISTS(SELECT 1 FROM user_follows WHERE follower_id = $2 AND following_id = users.id)
		ELSE FALSE END AS is_following, followers_count, following_count, pets_count, created_at
		FROM users WHERE id = $1
	`

	var profile domain.UserProfile
	err := r.db.QueryRow(ctx, query, targetID, viewerID).Scan(&profile.ID, &profile.Email, &profile.Username,
		&profile.FullName, &profile.Role, &profile.Title, &profile.AvatarURL, &profile.IsVerified, &profile.IsFollowing,
		&profile.FollowersCount, &profile.FollowingCount, &profile.PetsCount, &profile.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
	}

	return &profile, err
}

func (r *PostgresSocialRepository) ToggleFollow(
	ctx context.Context, followerID, followingID uuid.UUID,
) (bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO user_follows(follower_id, following_id, created_at) VALUES ($1, $2) 
		ON CONFLICT DO NOTHING 
	`
	tag, err := tx.Exec(ctx, query)
	if err != nil {
		return false, err
	}

	if tag.RowsAffected() > 0 {
		if _, err := tx.Exec(ctx,
			"UPDATE users SET following_count = following_count + 1 WHERE id = $1", followerID); err != nil {
			return false, err
		}
		if _, err := tx.Exec(ctx,
			"UPDATE users SET followers_count = followers_count + 1 WHERE id = $1", followingID); err != nil {
			return false, err
		}
		if err := tx.Commit(ctx); err != nil {
			return false, err
		}
		return true, nil
	}

	delQuery := `DELETE FROM user_follows WHERE follower_id = $1 AND following_id = $2`
	if _, err := tx.Exec(ctx, delQuery, followerID, followingID); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, "UPDATE users SET following_count = GREATEST(0, following_count - 1) "+
		"WHERE id = $1", followerID); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, "UPDATE users SET followers_count = GREATEST(0, followers_count - 1) "+
		"WHERE id = $1", followingID); err != nil {
		return false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return false, err
	}

	return false, nil
}

func (r *PostgresSocialRepository) CreateApplication(
	ctx context.Context, app *domain.AdoptionApplication,
) error {
	query := `
		INSERT INTO adoption_applications (pet_id, applicant_id, shelter_id, message, reply_deadline_at) 
		VALUES ($1, $2, $3, $4, NOW() + INTERVAL '3 days')
		RETURNING id, status, reply_deadline_at, created_at
	`

	err := r.db.QueryRow(ctx, query, app.PetID, app.ApplicantID, app.ShelterID, app.Message).Scan(&app.ID, &app.Status,
		&app.ReplyDeadlineAt, &app.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrConflict
		}

		return err
	}

	return nil
}
