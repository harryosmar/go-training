package usecase

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/harryosmar/go-training/example10-clean-architecture/dto"
	"github.com/harryosmar/go-training/example10-clean-architecture/entity"
	"github.com/harryosmar/go-training/example10-clean-architecture/repository"
)

// UserUseCase contains business logic for user operations
// It orchestrates between repositories and applies business rules
type UserUseCase struct {
	userRepo repository.UserRepository
}

// NewUserUseCase creates a new user use case
func NewUserUseCase(userRepo repository.UserRepository) *UserUseCase {
	return &UserUseCase{
		userRepo: userRepo,
	}
}

// CreateUser handles the business logic for creating a new user
func (uc *UserUseCase) CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error) {
	// Business validation
	if err := uc.validateCreateUserRequest(req); err != nil {
		return nil, err
	}

	// Check if username or email already exists
	if _, err := uc.userRepo.GetByUsername(ctx, req.Username); err == nil {
		return nil, fmt.Errorf("username '%s' is already taken", req.Username)
	}

	if _, err := uc.userRepo.GetByEmail(ctx, req.Email); err == nil {
		return nil, fmt.Errorf("email '%s' is already registered", req.Email)
	}

	// Hash password (in production, use bcrypt or similar)
	hashedPassword := uc.hashPassword(req.Password)

	// Create entity
	user := &entity.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPassword,
		FullName: req.FullName,
		IsActive: true,
	}

	// Save to repository
	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Convert to response DTO
	return uc.entityToResponse(user), nil
}

// GetUser retrieves a user by ID
func (uc *UserUseCase) GetUser(ctx context.Context, id int) (*dto.UserResponse, error) {
	if id <= 0 {
		return nil, errors.New("invalid user ID")
	}

	user, err := uc.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return uc.entityToResponse(user), nil
}

// UpdateUser handles the business logic for updating user information
func (uc *UserUseCase) UpdateUser(ctx context.Context, id int, req dto.UpdateUserRequest) (*dto.UserResponse, error) {
	if id <= 0 {
		return nil, errors.New("invalid user ID")
	}

	// Get existing user
	user, err := uc.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Apply updates
	if req.FullName != nil {
		if err := uc.validateFullName(*req.FullName); err != nil {
			return nil, err
		}
		user.FullName = *req.FullName
	}

	if req.Email != nil {
		if err := uc.validateEmail(*req.Email); err != nil {
			return nil, err
		}
		// Check if new email is already taken by another user
		if existingUser, err := uc.userRepo.GetByEmail(ctx, *req.Email); err == nil && existingUser.ID != id {
			return nil, fmt.Errorf("email '%s' is already registered", *req.Email)
		}
		user.Email = *req.Email
	}

	// Save changes
	if err := uc.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return uc.entityToResponse(user), nil
}

// DeleteUser handles the business logic for deleting a user
func (uc *UserUseCase) DeleteUser(ctx context.Context, id int) error {
	if id <= 0 {
		return errors.New("invalid user ID")
	}

	// Check if user exists
	if _, err := uc.userRepo.GetByID(ctx, id); err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// Business rule: Could check if user has pending orders, etc.
	// For now, just delete

	if err := uc.userRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

// ListUsers retrieves a paginated list of users
func (uc *UserUseCase) ListUsers(ctx context.Context, req dto.ListUsersRequest) (*dto.ListUsersResponse, error) {
	// Validate pagination parameters
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 10
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	// Calculate offset
	offset := (req.Page - 1) * req.PageSize

	// Get users from repository
	users, totalCount, err := uc.userRepo.List(ctx, req.PageSize, offset, req.Search, req.IsActive)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	// Convert to response DTOs
	userResponses := make([]dto.UserResponse, len(users))
	for i, user := range users {
		userResponses[i] = *uc.entityToResponse(&user)
	}

	// Calculate total pages
	totalPages := int(math.Ceil(float64(totalCount) / float64(req.PageSize)))

	return &dto.ListUsersResponse{
		Users:      userResponses,
		TotalCount: totalCount,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// Login handles user authentication
func (uc *UserUseCase) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error) {
	// Validate request
	if req.Username == "" || req.Password == "" {
		return nil, errors.New("username and password are required")
	}

	// Get user by username
	user, err := uc.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		return nil, errors.New("invalid username or password")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, errors.New("user account is inactive")
	}

	// Verify password
	hashedPassword := uc.hashPassword(req.Password)
	if user.Password != hashedPassword {
		return nil, errors.New("invalid username or password")
	}

	// Generate token (in production, use JWT or similar)
	token := uc.generateToken(user)

	return &dto.LoginResponse{
		Token:     token,
		ExpiresAt: uc.getTokenExpiration(),
		User:      *uc.entityToResponse(user),
	}, nil
}

// ===== PRIVATE HELPER METHODS =====

// validateCreateUserRequest validates the create user request
func (uc *UserUseCase) validateCreateUserRequest(req dto.CreateUserRequest) error {
	if err := uc.validateUsername(req.Username); err != nil {
		return err
	}
	if err := uc.validateEmail(req.Email); err != nil {
		return err
	}
	if err := uc.validatePassword(req.Password); err != nil {
		return err
	}
	if err := uc.validateFullName(req.FullName); err != nil {
		return err
	}
	return nil
}

// validateUsername validates username format
func (uc *UserUseCase) validateUsername(username string) error {
	if len(username) < 3 {
		return errors.New("username must be at least 3 characters")
	}
	if len(username) > 50 {
		return errors.New("username must not exceed 50 characters")
	}
	// Only alphanumeric and underscore
	for _, char := range username {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') || char == '_') {
			return errors.New("username can only contain letters, numbers, and underscores")
		}
	}
	return nil
}

// validateEmail validates email format
func (uc *UserUseCase) validateEmail(email string) error {
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return errors.New("invalid email format")
	}
	if len(email) < 5 || len(email) > 100 {
		return errors.New("email length must be between 5 and 100 characters")
	}
	return nil
}

// validatePassword validates password strength
func (uc *UserUseCase) validatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	// In production, add more rules: uppercase, lowercase, numbers, special chars
	return nil
}

// validateFullName validates full name
func (uc *UserUseCase) validateFullName(fullName string) error {
	if len(strings.TrimSpace(fullName)) < 2 {
		return errors.New("full name must be at least 2 characters")
	}
	if len(fullName) > 100 {
		return errors.New("full name must not exceed 100 characters")
	}
	return nil
}

// hashPassword simulates password hashing (use bcrypt in production!)
func (uc *UserUseCase) hashPassword(password string) string {
	// In production, use: bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return "hashed_" + password
}

// generateToken simulates token generation (use JWT in production!)
func (uc *UserUseCase) generateToken(user *entity.User) string {
	// In production, generate a proper JWT token
	return fmt.Sprintf("token_%s_%d", user.Username, user.ID)
}

// getTokenExpiration returns token expiration time
func (uc *UserUseCase) getTokenExpiration() time.Time {
	// Token expires in 24 hours
	return time.Now().Add(24 * time.Hour)
}

// entityToResponse converts entity to response DTO
func (uc *UserUseCase) entityToResponse(user *entity.User) *dto.UserResponse {
	return &dto.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		FullName:  user.FullName,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt,
	}
}
