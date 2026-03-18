package service

import (
	"context"
	"strings"

	"game-backend-platform/internal/profile/dto"
	"game-backend-platform/internal/profile/repository"
)

type ProfileService struct {
	profileRepo *repository.ProfileRepository
}

func NewProfileService(profileRepo *repository.ProfileRepository) *ProfileService {
	return &ProfileService{profileRepo: profileRepo}
}

func (s *ProfileService) GetMe(ctx context.Context, userID string) (*dto.ProfileResponse, error) {
	profile, err := s.profileRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &dto.ProfileResponse{
		UserID:      profile.UserID,
		DisplayName: profile.DisplayName,
		Level:       profile.Level,
		XP:          profile.XP,
		AvatarURL:   profile.AvatarURL,
	}, nil
}

func (s *ProfileService) UpdateMe(ctx context.Context, userID string, req dto.UpdateProfileRequest) (*dto.UpdateProfileResponse, error) {
	req.DisplayName = strings.TrimSpace(req.DisplayName)

	profile, err := s.profileRepo.UpdateByUserID(ctx, userID, req.DisplayName, req.AvatarURL)
	if err != nil {
		return nil, err
	}

	return &dto.UpdateProfileResponse{
		UserID:      profile.UserID,
		DisplayName: profile.DisplayName,
		Level:       profile.Level,
		XP:          profile.XP,
		AvatarURL:   profile.AvatarURL,
		Message:     "profile updated successfully",
	}, nil
}

func (s *ProfileService) AddXP(ctx context.Context, userID string, req dto.AddXPRequest) (*dto.AddXPResponse, error) {
	profile, err := s.profileRepo.AddXP(ctx, userID, req.Amount)
	if err != nil {
		return nil, err
	}

	level := profile.Level
	xp := profile.XP

	for xp >= 100 {
		xp -= 100
		level++
	}

	updatedProfile, err := s.profileRepo.UpdateProgression(ctx, userID, level, xp)
	if err != nil {
		return nil, err
	}

	return &dto.AddXPResponse{
		UserID:      updatedProfile.UserID,
		DisplayName: updatedProfile.DisplayName,
		Level:       updatedProfile.Level,
		XP:          updatedProfile.XP,
		AvatarURL:   updatedProfile.AvatarURL,
		Message:     "xp added successfully",
	}, nil
}