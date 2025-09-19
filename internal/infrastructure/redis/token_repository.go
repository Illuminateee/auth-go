package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Illuminateee/auth-go.git/internal/domain/repository"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// tokenRepository implements the TokenRepository interface
type tokenRepository struct {
	client *redis.Client
}

// NewTokenRepository creates a new token repository
func NewTokenRepository(client *redis.Client) repository.TokenRepository {
	return &tokenRepository{client: client}
}

// StoreRefreshToken stores a refresh token in Redis
func (r *tokenRepository) StoreRefreshToken(ctx context.Context, userID uuid.UUID, token string, expiration int64) error {
	key := fmt.Sprintf("refresh_token:%s", token)

	tokenData := map[string]interface{}{
		"user_id":    userID.String(),
		"created_at": time.Now().Unix(),
	}

	jsonData, err := json.Marshal(tokenData)
	if err != nil {
		return fmt.Errorf("failed to marshal token data: %w", err)
	}

	duration := time.Duration(expiration) * time.Second
	err = r.client.Set(ctx, key, jsonData, duration).Err()
	if err != nil {
		return fmt.Errorf("failed to store refresh token: %w", err)
	}

	// Also store user's active tokens for easy cleanup
	userTokensKey := fmt.Sprintf("user_tokens:%s", userID.String())
	err = r.client.SAdd(ctx, userTokensKey, token).Err()
	if err != nil {
		return fmt.Errorf("failed to add token to user's token set: %w", err)
	}

	// Set expiration for user tokens set
	err = r.client.Expire(ctx, userTokensKey, duration).Err()
	if err != nil {
		return fmt.Errorf("failed to set expiration for user tokens set: %w", err)
	}

	return nil
}

// GetRefreshToken retrieves user ID from refresh token
func (r *tokenRepository) GetRefreshToken(ctx context.Context, token string) (uuid.UUID, error) {
	key := fmt.Sprintf("refresh_token:%s", token)

	jsonData, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return uuid.Nil, fmt.Errorf("refresh token not found or expired")
		}
		return uuid.Nil, fmt.Errorf("failed to get refresh token: %w", err)
	}

	var tokenData map[string]interface{}
	err = json.Unmarshal([]byte(jsonData), &tokenData)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to unmarshal token data: %w", err)
	}

	userIDStr, ok := tokenData["user_id"].(string)
	if !ok {
		return uuid.Nil, fmt.Errorf("invalid token data format")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user ID format: %w", err)
	}

	return userID, nil
}

// DeleteRefreshToken deletes a refresh token
func (r *tokenRepository) DeleteRefreshToken(ctx context.Context, token string) error {
	key := fmt.Sprintf("refresh_token:%s", token)

	// First get the user ID to clean up user tokens set
	userID, err := r.GetRefreshToken(ctx, token)
	if err != nil {
		// Token might already be expired or deleted, continue with deletion
	} else {
		userTokensKey := fmt.Sprintf("user_tokens:%s", userID.String())
		r.client.SRem(ctx, userTokensKey, token)
	}

	err = r.client.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to delete refresh token: %w", err)
	}

	return nil
}

// DeleteAllUserTokens deletes all refresh tokens for a user
func (r *tokenRepository) DeleteAllUserTokens(ctx context.Context, userID uuid.UUID) error {
	userTokensKey := fmt.Sprintf("user_tokens:%s", userID.String())

	// Get all tokens for the user
	tokens, err := r.client.SMembers(ctx, userTokensKey).Result()
	if err != nil {
		return fmt.Errorf("failed to get user tokens: %w", err)
	}

	// Delete each token
	for _, token := range tokens {
		tokenKey := fmt.Sprintf("refresh_token:%s", token)
		r.client.Del(ctx, tokenKey)
	}

	// Delete the user tokens set
	err = r.client.Del(ctx, userTokensKey).Err()
	if err != nil {
		return fmt.Errorf("failed to delete user tokens set: %w", err)
	}

	return nil
}
