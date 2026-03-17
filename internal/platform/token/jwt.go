package token

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenService struct {
	secret               []byte
	accessExpiresMinutes int
	refreshExpiresHours  int
}

type AccessTokenClaims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func NewTokenService() (*TokenService, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET is not set")
	}

	accessMin := 15
	if v := os.Getenv("JWT_ACCESS_EXPIRES_MINUTES"); v != "" {
		parsed, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("invalid JWT_ACCESS_EXPIRES_MINUTES: %w", err)
		}
		accessMin = parsed
	}

	refreshHours := 168
	if v := os.Getenv("JWT_REFRESH_EXPIRES_HOURS"); v != "" {
		parsed, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("invalid JWT_REFRESH_EXPIRES_HOURS: %w", err)
		}
		refreshHours = parsed
	}

	return &TokenService{
		secret:               []byte(secret),
		accessExpiresMinutes: accessMin,
		refreshExpiresHours:  refreshHours,
	}, nil
}

func (s *TokenService) GenerateAccessToken(userID, username string) (string, time.Time, error) {
	expiresAt := time.Now().Add(time.Duration(s.accessExpiresMinutes) * time.Minute)

	claims := AccessTokenClaims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", time.Time{}, err
	}

	return signed, expiresAt, nil
}

func (s *TokenService) GenerateRefreshToken() (string, time.Time, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", time.Time{}, err
	}

	token := hex.EncodeToString(b)
	expiresAt := time.Now().Add(time.Duration(s.refreshExpiresHours) * time.Hour)
	return token, expiresAt, nil
}

func (s *TokenService) ParseAccessToken(tokenString string) (*AccessTokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &AccessTokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*AccessTokenClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}