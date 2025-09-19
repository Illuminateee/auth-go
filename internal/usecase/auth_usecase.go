package usecase

import (
	"context"

	"github.com/Illuminateee/auth-go.git/internal/domain/entity"
)

// AuthUsecase defines the contract for authentication business logic
type AuthUsecase interface {
	Signup(ctx context.Context, req *entity.SignupRequest) (*entity.UserResponse, error)
	Login(ctx context.Context, req *entity.LoginRequest) (*entity.AuthTokens, error)
	RefreshToken(ctx context.Context, req *entity.RefreshTokenRequest) (*entity.AuthTokens, error)
	Logout(ctx context.Context, refreshToken string) error
	GetUserProfile(ctx context.Context, userID string) (*entity.UserResponse, error)
}
