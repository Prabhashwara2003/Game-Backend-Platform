package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RefreshTokenRepository struct {
	redis *redis.Client
}

func NewRefreshTokenRepository(redis *redis.Client) *RefreshTokenRepository {
	return &RefreshTokenRepository{redis: redis}
}

func (r *RefreshTokenRepository) Save(ctx context.Context, token, userID string, expiresAt time.Time) error {
	key := fmt.Sprintf("refresh_token:%s", token)
	ttl := time.Until(expiresAt)
	return r.redis.Set(ctx, key, userID, ttl).Err()
}

func (r *RefreshTokenRepository) GetUserIDByToken(ctx context.Context, token string) (string, error) {
	key := fmt.Sprintf("refresh_token:%s", token)
	return r.redis.Get(ctx, key).Result()
}

func (r *RefreshTokenRepository) Delete(ctx context.Context, token string) error {
	key := fmt.Sprintf("refresh_token:%s", token)
	return r.redis.Del(ctx, key).Err()
}