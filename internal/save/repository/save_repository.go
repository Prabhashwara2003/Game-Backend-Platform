package repository

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"

	saveModel "game-backend-platform/internal/save/model"
)

type SaveRepository struct {
	db *pgxpool.Pool
}

func NewSaveRepository(db *pgxpool.Pool) *SaveRepository {
	return &SaveRepository{db: db}
}

func (r *SaveRepository) FindByUserID(ctx context.Context, userID string) (*saveModel.CloudSave, error) {
	var save saveModel.CloudSave

	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, save_data, last_saved_at, created_at, updated_at
		FROM cloud_saves
		WHERE user_id = $1
	`, userID).Scan(
		&save.ID,
		&save.UserID,
		&save.SaveData,
		&save.LastSavedAt,
		&save.CreatedAt,
		&save.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &save, nil
}

func (r *SaveRepository) Upsert(ctx context.Context, userID string, saveData map[string]interface{}) (*saveModel.CloudSave, error) {
	jsonData, err := json.Marshal(saveData)
	if err != nil {
		return nil, err
	}

	var save saveModel.CloudSave

	err = r.db.QueryRow(ctx, `
		INSERT INTO cloud_saves (user_id, save_data, last_saved_at, created_at, updated_at)
		VALUES ($1, $2, NOW(), NOW(), NOW())
		ON CONFLICT (user_id)
		DO UPDATE SET
			save_data = EXCLUDED.save_data,
			last_saved_at = NOW(),
			updated_at = NOW()
		RETURNING id, user_id, save_data, last_saved_at, created_at, updated_at
	`, userID, jsonData).Scan(
		&save.ID,
		&save.UserID,
		&save.SaveData,
		&save.LastSavedAt,
		&save.CreatedAt,
		&save.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &save, nil
}