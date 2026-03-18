package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	profileModel "game-backend-platform/internal/profile/model"
)

type ProfileRepository struct {
	db *pgxpool.Pool
}

func NewProfileRepository(db *pgxpool.Pool) *ProfileRepository {
	return &ProfileRepository{db: db}
}

func (r *ProfileRepository) FindByUserID(ctx context.Context, userID string) (*profileModel.PlayerProfile, error) {
	var profile profileModel.PlayerProfile

	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, display_name, level, xp, avatar_url, created_at, updated_at
		FROM player_profiles
		WHERE user_id = $1
	`, userID).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.DisplayName,
		&profile.Level,
		&profile.XP,
		&profile.AvatarURL,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &profile, nil
}

func (r *ProfileRepository) UpdateByUserID(ctx context.Context, userID, displayName string, avatarURL *string) (*profileModel.PlayerProfile, error) {
	var profile profileModel.PlayerProfile

	err := r.db.QueryRow(ctx, `
		UPDATE player_profiles
		SET display_name = $2,
		    avatar_url = $3,
		    updated_at = NOW()
		WHERE user_id = $1
		RETURNING id, user_id, display_name, level, xp, avatar_url, created_at, updated_at
	`, userID, displayName, avatarURL).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.DisplayName,
		&profile.Level,
		&profile.XP,
		&profile.AvatarURL,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &profile, nil
}

func (r *ProfileRepository) AddXP(ctx context.Context, userID string, amount int) (*profileModel.PlayerProfile, error) {
	var profile profileModel.PlayerProfile

	err := r.db.QueryRow(ctx, `
		UPDATE player_profiles
		SET xp = xp + $2,
		    updated_at = NOW()
		WHERE user_id = $1
		RETURNING id, user_id, display_name, level, xp, avatar_url, created_at, updated_at
	`, userID, amount).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.DisplayName,
		&profile.Level,
		&profile.XP,
		&profile.AvatarURL,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &profile, nil
}

func (r *ProfileRepository) UpdateProgression(ctx context.Context, userID string, level, xp int) (*profileModel.PlayerProfile, error) {
	var profile profileModel.PlayerProfile

	err := r.db.QueryRow(ctx, `
		UPDATE player_profiles
		SET level = $2,
		    xp = $3,
		    updated_at = NOW()
		WHERE user_id = $1
		RETURNING id, user_id, display_name, level, xp, avatar_url, created_at, updated_at
	`, userID, level, xp).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.DisplayName,
		&profile.Level,
		&profile.XP,
		&profile.AvatarURL,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &profile, nil
}