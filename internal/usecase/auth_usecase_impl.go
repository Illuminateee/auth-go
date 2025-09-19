package usecase

import (
	"context"
	"fmt"

	"github.com/Illuminateee/auth-go.git/internal/domain/entity"
	"github.com/Illuminateee/auth-go.git/internal/domain/repository"
	"github.com/Illuminateee/auth-go.git/internal/infrastructure/jwt"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// authUsecase implements AuthUsecase interface
type authUsecase struct {
	userRepo  repository.UserRepository
	tokenRepo repository.TokenRepository
	jwtSvc    *jwt.Service
}

// NewAuthUsecase creates a new auth usecase
func NewAuthUsecase(
	userRepo repository.UserRepository,
	tokenRepo repository.TokenRepository,
	jwtSvc *jwt.Service,
) AuthUsecase {
	return &authUsecase{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
		jwtSvc:    jwtSvc,
	}
}

// Signup creates a new user account
func (u *authUsecase) Signup(ctx context.Context, req *entity.SignupRequest) (*entity.UserResponse, error) {
	// Check if user already exists
	exists, err := u.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check if user exists: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user entity
	user := &entity.User{
		Email:     req.Email,
		Password:  string(hashedPassword),
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}

	// Save user to database
	err = u.userRepo.Create(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user.ToResponse(), nil
}

// Login authenticates user and returns tokens
func (u *authUsecase) Login(ctx context.Context, req *entity.LoginRequest) (*entity.AuthTokens, error) {
	// Get user by email
	user, err := u.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, fmt.Errorf("user account is inactive")
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	// Generate access token
	accessToken, err := u.jwtSvc.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Generate refresh token
	refreshToken, expiration, err := u.jwtSvc.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store refresh token in Redis
	err = u.tokenRepo.StoreRefreshToken(ctx, user.ID, refreshToken, expiration)
	if err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return &entity.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    u.jwtSvc.GetAccessTokenDuration(),
	}, nil
}

// RefreshToken generates new tokens using refresh token
func (u *authUsecase) RefreshToken(ctx context.Context, req *entity.RefreshTokenRequest) (*entity.AuthTokens, error) {
	// Validate refresh token
	claims, err := u.jwtSvc.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Check if refresh token exists in Redis
	userID, err := u.tokenRepo.GetRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("refresh token not found or expired")
	}

	// Verify user ID matches
	if userID != claims.UserID {
		return nil, fmt.Errorf("invalid refresh token")
	}

	// Get user from database
	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, fmt.Errorf("user account is inactive")
	}

	// Delete old refresh token
	err = u.tokenRepo.DeleteRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		// Log error but don't fail the request
		fmt.Printf("Failed to delete old refresh token: %v\n", err)
	}

	// Generate new access token
	accessToken, err := u.jwtSvc.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Generate new refresh token
	refreshToken, expiration, err := u.jwtSvc.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store new refresh token in Redis
	err = u.tokenRepo.StoreRefreshToken(ctx, user.ID, refreshToken, expiration)
	if err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return &entity.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    u.jwtSvc.GetAccessTokenDuration(),
	}, nil
}

// Logout invalidates the refresh token
func (u *authUsecase) Logout(ctx context.Context, refreshToken string) error {
	// Delete refresh token from Redis
	err := u.tokenRepo.DeleteRefreshToken(ctx, refreshToken)
	if err != nil {
		return fmt.Errorf("failed to logout: %w", err)
	}

	return nil
}

// GetUserProfile retrieves user profile by ID
func (u *authUsecase) GetUserProfile(ctx context.Context, userID string) (*entity.UserResponse, error) {
	// Parse user ID
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID format: %w", err)
	}

	// Get user from database
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	return user.ToResponse(), nil
}
