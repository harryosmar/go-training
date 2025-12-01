package usecase

import (
	"context"

	"github.com/harryosmar/go-training/example10-clean-architecture/dto"
)

// UserUseCaseInterface defines the interface for user business logic operations
// This interface allows for easy mocking in tests
type UserUseCaseInterface interface {
	CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error)
	GetUser(ctx context.Context, id int) (*dto.UserResponse, error)
	UpdateUser(ctx context.Context, id int, req dto.UpdateUserRequest) (*dto.UserResponse, error)
	DeleteUser(ctx context.Context, id int) error
	ListUsers(ctx context.Context, req dto.ListUsersRequest) (*dto.ListUsersResponse, error)
	Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error)
}

// Ensure UserUseCase implements the interface
var _ UserUseCaseInterface = (*UserUseCase)(nil)
