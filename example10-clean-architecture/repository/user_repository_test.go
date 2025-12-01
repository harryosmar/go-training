package repository

import (
	"context"
	"testing"

	"github.com/harryosmar/go-training/example10-clean-architecture/entity"
)

// TestCreateUser tests the Create method of UserRepository
func TestCreateUser(t *testing.T) {
	repo := NewInMemoryUserRepository()

	user := &entity.User{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "hashedpassword",
		FullName: "Test User",
		IsActive: true,
	}

	// Test successful creation
	err := repo.Create(context.Background(), user)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if user.ID == 0 {
		t.Error("Expected user ID to be assigned")
	}

	if user.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}

	// Test duplicate username
	duplicateUser := &entity.User{
		Username: "testuser",
		Email:    "another@example.com",
		Password: "hashedpassword",
		FullName: "Another User",
	}

	err = repo.Create(context.Background(), duplicateUser)
	if err == nil {
		t.Error("Expected error for duplicate username")
	}

	// Test duplicate email
	duplicateEmail := &entity.User{
		Username: "anotheruser",
		Email:    "test@example.com",
		Password: "hashedpassword",
		FullName: "Another User",
	}

	err = repo.Create(context.Background(), duplicateEmail)
	if err == nil {
		t.Error("Expected error for duplicate email")
	}

	// Test nil user
	err = repo.Create(context.Background(), nil)
	if err == nil {
		t.Error("Expected error for nil user")
	}
}

// TestGetUserByID tests the GetByID method
func TestGetUserByID(t *testing.T) {
	repo := NewInMemoryUserRepository()

	user := &entity.User{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "hashedpassword",
		FullName: "Test User",
	}

	repo.Create(context.Background(), user)

	// Test successful retrieval
	retrieved, err := repo.GetByID(context.Background(), user.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if retrieved.Username != user.Username {
		t.Errorf("Expected username %s, got %s", user.Username, retrieved.Username)
	}

	// Test non-existent ID
	_, err = repo.GetByID(context.Background(), 9999)
	if err == nil {
		t.Error("Expected error for non-existent ID")
	}
}

// TestGetUserByUsername tests the GetByUsername method
func TestGetUserByUsername(t *testing.T) {
	repo := NewInMemoryUserRepository()

	user := &entity.User{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "hashedpassword",
		FullName: "Test User",
	}

	repo.Create(context.Background(), user)

	// Test successful retrieval
	retrieved, err := repo.GetByUsername(context.Background(), "testuser")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if retrieved.Email != user.Email {
		t.Errorf("Expected email %s, got %s", user.Email, retrieved.Email)
	}

	// Test non-existent username
	_, err = repo.GetByUsername(context.Background(), "nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent username")
	}
}

// TestUpdateUser tests the Update method
func TestUpdateUser(t *testing.T) {
	repo := NewInMemoryUserRepository()

	user := &entity.User{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "hashedpassword",
		FullName: "Test User",
	}

	repo.Create(context.Background(), user)

	// Test successful update
	user.FullName = "Updated Name"
	user.Email = "updated@example.com"

	err := repo.Update(context.Background(), user)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	retrieved, _ := repo.GetByID(context.Background(), user.ID)
	if retrieved.FullName != "Updated Name" {
		t.Errorf("Expected full name to be updated")
	}

	// Test update non-existent user
	nonExistent := &entity.User{
		ID:       9999,
		Username: "nonexistent",
		Email:    "none@example.com",
	}

	err = repo.Update(context.Background(), nonExistent)
	if err == nil {
		t.Error("Expected error for non-existent user")
	}

	// Test nil user
	err = repo.Update(context.Background(), nil)
	if err == nil {
		t.Error("Expected error for nil user")
	}
}

// TestDeleteUser tests the Delete method
func TestDeleteUser(t *testing.T) {
	repo := NewInMemoryUserRepository()

	user := &entity.User{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "hashedpassword",
		FullName: "Test User",
	}

	repo.Create(context.Background(), user)

	// Test successful deletion
	err := repo.Delete(context.Background(), user.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify user is deleted
	_, err = repo.GetByID(context.Background(), user.ID)
	if err == nil {
		t.Error("Expected error when getting deleted user")
	}

	// Test delete non-existent user
	err = repo.Delete(context.Background(), 9999)
	if err == nil {
		t.Error("Expected error for non-existent user")
	}
}

// TestListUsers tests the List method with pagination and filtering
func TestListUsers(t *testing.T) {
	repo := NewInMemoryUserRepository()

	// Create test users
	users := []*entity.User{
		{Username: "alice", Email: "alice@example.com", FullName: "Alice Smith", IsActive: true},
		{Username: "bob", Email: "bob@example.com", FullName: "Bob Jones", IsActive: true},
		{Username: "carol", Email: "carol@example.com", FullName: "Carol White", IsActive: false},
		{Username: "david", Email: "david@example.com", FullName: "David Brown", IsActive: true},
	}

	for _, user := range users {
		user.Password = "hashedpassword"
		repo.Create(context.Background(), user)
	}

	// Test list all users
	results, total, err := repo.List(context.Background(), 10, 0, "", nil)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if total != 4 {
		t.Errorf("Expected 4 total users, got %d", total)
	}

	if len(results) != 4 {
		t.Errorf("Expected 4 results, got %d", len(results))
	}

	// Test pagination
	results, total, err = repo.List(context.Background(), 2, 0, "", nil)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results with limit, got %d", len(results))
	}

	if total != 4 {
		t.Errorf("Expected total to still be 4, got %d", total)
	}

	// Test offset
	results, _, err = repo.List(context.Background(), 2, 2, "", nil)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results with offset, got %d", len(results))
	}

	// Test search
	results, total, err = repo.List(context.Background(), 10, 0, "alice", nil)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if total != 1 {
		t.Errorf("Expected 1 result for search 'alice', got %d", total)
	}

	// Test filter by active status
	isActive := true
	results, total, err = repo.List(context.Background(), 10, 0, "", &isActive)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if total != 3 {
		t.Errorf("Expected 3 active users, got %d", total)
	}

	// Test filter inactive
	isActive = false
	results, total, err = repo.List(context.Background(), 10, 0, "", &isActive)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if total != 1 {
		t.Errorf("Expected 1 inactive user, got %d", total)
	}
}

// TestGetUserByEmail tests the GetByEmail method
func TestGetUserByEmail(t *testing.T) {
	repo := NewInMemoryUserRepository()

	user := &entity.User{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "hashedpassword",
		FullName: "Test User",
	}

	repo.Create(context.Background(), user)

	// Test successful retrieval
	retrieved, err := repo.GetByEmail(context.Background(), "test@example.com")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if retrieved.Username != user.Username {
		t.Errorf("Expected username %s, got %s", user.Username, retrieved.Username)
	}

	// Test non-existent email
	_, err = repo.GetByEmail(context.Background(), "nonexistent@example.com")
	if err == nil {
		t.Error("Expected error for non-existent email")
	}
}
