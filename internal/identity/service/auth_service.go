package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"game-backend-platform/internal/identity/dto"
	"game-backend-platform/internal/identity/repository"
	"game-backend-platform/internal/platform/token"
)

var (
	ErrEmailAlreadyExists    = errors.New("email already exists")
	ErrUsernameAlreadyExists = errors.New("username already exists")
	ErrInvalidCredentials    = errors.New("invalid credentials")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
)

type AuthService struct {
	userRepo         *repository.UserRepository
	refreshTokenRepo *repository.RefreshTokenRepository
	tokenService     *token.TokenService
}

func NewAuthService(
	userRepo *repository.UserRepository,
	refreshTokenRepo *repository.RefreshTokenRepository,
	tokenService *token.TokenService,
) *AuthService {
	return &AuthService{
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		tokenService:     tokenService,
	}
}

func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest) (*dto.RegisterResponse, error) {
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Username = strings.TrimSpace(req.Username)
	req.DisplayName = strings.TrimSpace(req.DisplayName)

	emailExists, err := s.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if emailExists {
		return nil, ErrEmailAlreadyExists
	}

	usernameExists, err := s.userRepo.ExistsByUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	if usernameExists {
		return nil, ErrUsernameAlreadyExists
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.CreateUserWithProfile(
		ctx,
		req.Email,
		req.Username,
		string(passwordHash),
		req.DisplayName,
	)
	if err != nil {
		return nil, err
	}

	return &dto.RegisterResponse{
		ID:          user.ID,
		Email:       user.Email,
		Username:    user.Username,
		DisplayName: req.DisplayName,
	}, nil
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error) {
	req.EmailOrUsername = strings.TrimSpace(strings.ToLower(req.EmailOrUsername))

	user, err := s.userRepo.FindByEmailOrUsername(ctx, req.EmailOrUsername)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	accessToken, accessExpiresAt, err := s.tokenService.GenerateAccessToken(user.ID, user.Username)
	if err != nil {
		return nil, err
	}

	refreshToken, refreshExpiresAt, err := s.tokenService.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	if err := s.refreshTokenRepo.Save(ctx, refreshToken, user.ID, refreshExpiresAt); err != nil {
		return nil, err
	}

	var res dto.LoginResponse
	res.AccessToken = accessToken
	res.RefreshToken = refreshToken
	res.TokenType = "Bearer"
	res.AccessExpiresAt = accessExpiresAt.Format(time.RFC3339)
	res.RefreshExpiresAt = refreshExpiresAt.Format(time.RFC3339)
	res.User.ID = user.ID
	res.User.Email = user.Email
	res.User.Username = user.Username

	return &res, nil
}

func (s *AuthService) Me(ctx context.Context, userID string) (*dto.MeResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &dto.MeResponse{
		ID:        user.ID,
		Email:     user.Email,
		Username:  user.Username,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}, nil
}

func (s *AuthService) Refresh(ctx context.Context, req dto.RefreshTokenRequest) (*dto.RefreshTokenResponse, error) {
	userID, err := s.refreshTokenRepo.GetUserIDByToken(ctx, req.RefreshToken)
	if err != nil || userID == "" {
		return nil, ErrInvalidRefreshToken
	}

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}

	accessToken, accessExpiresAt, err := s.tokenService.GenerateAccessToken(user.ID, user.Username)
	if err != nil {
		return nil, err
	}

	newRefreshToken, refreshExpiresAt, err := s.tokenService.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	if err := s.refreshTokenRepo.Delete(ctx, req.RefreshToken); err != nil {
		return nil, err
	}

	if err := s.refreshTokenRepo.Save(ctx, newRefreshToken, user.ID, refreshExpiresAt); err != nil {
		return nil, err
	}

	return &dto.RefreshTokenResponse{
		AccessToken:      accessToken,
		RefreshToken:     newRefreshToken,
		TokenType:        "Bearer",
		AccessExpiresAt:  accessExpiresAt.Format(time.RFC3339),
		RefreshExpiresAt: refreshExpiresAt.Format(time.RFC3339),
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, req dto.LogoutRequest) (*dto.LogoutResponse, error) {
	if err := s.refreshTokenRepo.Delete(ctx, req.RefreshToken); err != nil {
		return nil, err
	}

	return &dto.LogoutResponse{
		Message: "logged out successfully",
	}, nil
}