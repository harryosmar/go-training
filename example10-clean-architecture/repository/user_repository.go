package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/harryosmar/go-training/example10-clean-architecture/entity"
)

// UserRepository defines the interface for user data access
// This abstraction allows for different implementations (in-memory, SQL, NoSQL, etc.)
type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	GetByID(ctx context.Context, id int) (*entity.User, error)
	GetByUsername(ctx context.Context, username string) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, limit, offset int, search string, isActive *bool) ([]entity.User, int, error)
}

// InMemoryUserRepository is an in-memory implementation of UserRepository
// In production, this would be replaced with a database implementation
type InMemoryUserRepository struct {
	users  map[int]*entity.User
	nextID int
}

// NewInMemoryUserRepository creates a new in-memory user repository
func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users:  make(map[int]*entity.User),
		nextID: 1,
	}
}

// Create adds a new user to the repository
func (r *InMemoryUserRepository) Create(ctx context.Context, user *entity.User) error {
	if user == nil {
		return errors.New("user cannot be nil")
	}

	// Check if username already exists
	for _, u := range r.users {
		if u.Username == user.Username {
			return fmt.Errorf("username '%s' already exists", user.Username)
		}
		if u.Email == user.Email {
			return fmt.Errorf("email '%s' already exists", user.Email)
		}
	}

	// Assign ID and timestamps
	user.ID = r.nextID
	r.nextID++
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	// Store user
	r.users[user.ID] = user
	return nil
}

// GetByID retrieves a user by ID
func (r *InMemoryUserRepository) GetByID(ctx context.Context, id int) (*entity.User, error) {
	user, exists := r.users[id]
	if !exists {
		return nil, fmt.Errorf("user with ID %d not found", id)
	}
	return user, nil
}

// GetByUsername retrieves a user by username
func (r *InMemoryUserRepository) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	for _, user := range r.users {
		if user.Username == username {
			return user, nil
		}
	}
	return nil, fmt.Errorf("user with username '%s' not found", username)
}

// GetByEmail retrieves a user by email
func (r *InMemoryUserRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	for _, user := range r.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, fmt.Errorf("user with email '%s' not found", email)
}

// Update modifies an existing user
func (r *InMemoryUserRepository) Update(ctx context.Context, user *entity.User) error {
	if user == nil {
		return errors.New("user cannot be nil")
	}

	existing, exists := r.users[user.ID]
	if !exists {
		return fmt.Errorf("user with ID %d not found", user.ID)
	}

	// Check for duplicate username/email (excluding current user)
	for _, u := range r.users {
		if u.ID != user.ID {
			if u.Username == user.Username {
				return fmt.Errorf("username '%s' already exists", user.Username)
			}
			if u.Email == user.Email {
				return fmt.Errorf("email '%s' already exists", user.Email)
			}
		}
	}

	// Preserve created timestamp
	user.CreatedAt = existing.CreatedAt
	user.UpdatedAt = time.Now()

	r.users[user.ID] = user
	return nil
}

// Delete removes a user from the repository
func (r *InMemoryUserRepository) Delete(ctx context.Context, id int) error {
	if _, exists := r.users[id]; !exists {
		return fmt.Errorf("user with ID %d not found", id)
	}
	delete(r.users, id)
	return nil
}

// List retrieves users with pagination and filtering
func (r *InMemoryUserRepository) List(ctx context.Context, limit, offset int, search string, isActive *bool) ([]entity.User, int, error) {
	var filtered []entity.User

	// Filter users
	for _, user := range r.users {
		// Filter by active status if specified
		if isActive != nil && user.IsActive != *isActive {
			continue
		}

		// Filter by search term if specified
		if search != "" {
			searchLower := strings.ToLower(search)
			if !strings.Contains(strings.ToLower(user.Username), searchLower) &&
				!strings.Contains(strings.ToLower(user.Email), searchLower) &&
				!strings.Contains(strings.ToLower(user.FullName), searchLower) {
				continue
			}
		}

		filtered = append(filtered, *user)
	}

	totalCount := len(filtered)

	// Apply pagination
	start := offset
	end := offset + limit

	if start > len(filtered) {
		return []entity.User{}, totalCount, nil
	}

	if end > len(filtered) {
		end = len(filtered)
	}

	return filtered[start:end], totalCount, nil
}
