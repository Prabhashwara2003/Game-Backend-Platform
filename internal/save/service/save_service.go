package service

import (
	"context"
	"encoding/json"
	"time"

	"game-backend-platform/internal/save/dto"
	"game-backend-platform/internal/save/repository"
)

type SaveService struct {
	saveRepo *repository.SaveRepository
}

func NewSaveService(saveRepo *repository.SaveRepository) *SaveService {
	return &SaveService{saveRepo: saveRepo}
}

func (s *SaveService) GetSave(ctx context.Context, userID string) (*dto.GetSaveResponse, error) {
	save, err := s.saveRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(save.SaveData, &parsed); err != nil {
		return nil, err
	}

	return &dto.GetSaveResponse{
		UserID:      save.UserID,
		SaveData:    parsed,
		LastSavedAt: save.LastSavedAt.Format(time.RFC3339),
	}, nil
}

func (s *SaveService) UpdateSave(ctx context.Context, userID string, req dto.UpdateSaveRequest) (*dto.UpdateSaveResponse, error) {
	save, err := s.saveRepo.Upsert(ctx, userID, req.SaveData)
	if err != nil {
		return nil, err
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(save.SaveData, &parsed); err != nil {
		return nil, err
	}

	return &dto.UpdateSaveResponse{
		UserID:      save.UserID,
		SaveData:    parsed,
		LastSavedAt: save.LastSavedAt.Format(time.RFC3339),
		Message:     "cloud save updated successfully",
	}, nil
}