package usecase

import (
	"errors"
	"testing"

	"github.com/harryosmar/go-training/example10-clean-architecture/dto"
	"github.com/harryosmar/go-training/example10-clean-architecture/entity"
)

// MockUserRepository is a mock implementation of UserRepository for testing
type MockUserRepository struct {
	users                  map[int]*entity.User
	nextID                 int
	createError            error
	getByIDError           error
	updateError            error
	deleteError            error
	listError              error
	getUserByUsernameError error
	getUserByEmailError    error
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users:  make(map[int]*entity.User),
		nextID: 1,
	}
}

func (m *MockUserRepository) Create(user *entity.User) error {
	if m.createError != nil {
		return m.createError
	}
	user.ID = m.nextID
	m.nextID++
	m.users[user.ID] = user
	return nil
}

func (m *MockUserRepository) GetByID(id int) (*entity.User, error) {
	if m.getByIDError != nil {
		return nil, m.getByIDError
	}
	user, exists := m.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *MockUserRepository) GetByUsername(username string) (*entity.User, error) {
	if m.getUserByUsernameError != nil {
		return nil, m.getUserByUsernameError
	}
	for _, user := range m.users {
		if user.Username == username {
			return user, nil
		}
	}
	return nil, errors.New("user not found")
}

func (m *MockUserRepository) GetByEmail(email string) (*entity.User, error) {
	if m.getUserByEmailError != nil {
		return nil, m.getUserByEmailError
	}
	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, errors.New("user not found")
}

func (m *MockUserRepository) Update(user *entity.User) error {
	if m.updateError != nil {
		return m.updateError
	}
	if _, exists := m.users[user.ID]; !exists {
		return errors.New("user not found")
	}
	m.users[user.ID] = user
	return nil
}

func (m *MockUserRepository) Delete(id int) error {
	if m.deleteError != nil {
		return m.deleteError
	}
	if _, exists := m.users[id]; !exists {
		return errors.New("user not found")
	}
	delete(m.users, id)
	return nil
}

func (m *MockUserRepository) List(limit, offset int, search string, isActive *bool) ([]entity.User, int, error) {
	if m.listError != nil {
		return nil, 0, m.listError
	}
	var result []entity.User
	for _, user := range m.users {
		result = append(result, *user)
	}
	return result, len(result), nil
}

// TestCreateUser_Success tests successful user creation
func TestCreateUser_Success(t *testing.T) {
	mockRepo := NewMockUserRepository()
	useCase := NewUserUseCase(mockRepo)

	req := dto.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
		FullName: "Test User",
	}

	user, err := useCase.CreateUser(req)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if user == nil {
		t.Fatal("Expected user to be created")
	}

	if user.Username != req.Username {
		t.Errorf("Expected username %s, got %s", req.Username, user.Username)
	}

	if user.Email != req.Email {
		t.Errorf("Expected email %s, got %s", req.Email, user.Email)
	}
}

// TestCreateUser_InvalidUsername tests validation for invalid username
func TestCreateUser_InvalidUsername(t *testing.T) {
	mockRepo := NewMockUserRepository()
	useCase := NewUserUseCase(mockRepo)

	testCases := []struct {
		name     string
		username string
	}{
		{"too short", "ab"},
		{"too long", "a123456789012345678901234567890123456789012345678901"},
		{"invalid chars", "user@name"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := dto.CreateUserRequest{
				Username: tc.username,
				Email:    "test@example.com",
				Password: "password123",
				FullName: "Test User",
			}

			_, err := useCase.CreateUser(req)
			if err == nil {
				t.Errorf("Expected error for %s", tc.name)
			}
		})
	}
}

// TestCreateUser_InvalidEmail tests validation for invalid email
func TestCreateUser_InvalidEmail(t *testing.T) {
	mockRepo := NewMockUserRepository()
	useCase := NewUserUseCase(mockRepo)

	testCases := []struct {
		name  string
		email string
	}{
		{"no @", "testexample.com"},
		{"no domain", "test@"},
		{"no dot", "test@example"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := dto.CreateUserRequest{
				Username: "testuser",
				Email:    tc.email,
				Password: "password123",
				FullName: "Test User",
			}

			_, err := useCase.CreateUser(req)
			if err == nil {
				t.Errorf("Expected error for %s", tc.name)
			}
		})
	}
}

// TestCreateUser_ShortPassword tests validation for short password
func TestCreateUser_ShortPassword(t *testing.T) {
	mockRepo := NewMockUserRepository()
	useCase := NewUserUseCase(mockRepo)

	req := dto.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "short",
		FullName: "Test User",
	}

	_, err := useCase.CreateUser(req)
	if err == nil {
		t.Error("Expected error for short password")
	}
}

// TestCreateUser_DuplicateUsername tests duplicate username handling
func TestCreateUser_DuplicateUsername(t *testing.T) {
	mockRepo := NewMockUserRepository()
	useCase := NewUserUseCase(mockRepo)

	// Create first user
	req1 := dto.CreateUserRequest{
		Username: "testuser",
		Email:    "test1@example.com",
		Password: "password123",
		FullName: "Test User 1",
	}
	useCase.CreateUser(req1)

	// Try to create second user with same username
	req2 := dto.CreateUserRequest{
		Username: "testuser",
		Email:    "test2@example.com",
		Password: "password123",
		FullName: "Test User 2",
	}

	_, err := useCase.CreateUser(req2)
	if err == nil {
		t.Error("Expected error for duplicate username")
	}
}

// TestGetUser_Success tests successful user retrieval
func TestGetUser_Success(t *testing.T) {
	mockRepo := NewMockUserRepository()
	useCase := NewUserUseCase(mockRepo)

	// Create a user
	createReq := dto.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
		FullName: "Test User",
	}
	created, _ := useCase.CreateUser(createReq)

	// Get the user
	user, err := useCase.GetUser(created.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if user.Username != created.Username {
		t.Errorf("Expected username %s, got %s", created.Username, user.Username)
	}
}

// TestGetUser_InvalidID tests invalid user ID
func TestGetUser_InvalidID(t *testing.T) {
	mockRepo := NewMockUserRepository()
	useCase := NewUserUseCase(mockRepo)

	_, err := useCase.GetUser(0)
	if err == nil {
		t.Error("Expected error for invalid ID")
	}

	_, err = useCase.GetUser(-1)
	if err == nil {
		t.Error("Expected error for negative ID")
	}
}

// TestGetUser_NotFound tests user not found
func TestGetUser_NotFound(t *testing.T) {
	mockRepo := NewMockUserRepository()
	useCase := NewUserUseCase(mockRepo)

	_, err := useCase.GetUser(9999)
	if err == nil {
		t.Error("Expected error for non-existent user")
	}
}

// TestUpdateUser_Success tests successful user update
func TestUpdateUser_Success(t *testing.T) {
	mockRepo := NewMockUserRepository()
	useCase := NewUserUseCase(mockRepo)

	// Create a user
	createReq := dto.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
		FullName: "Test User",
	}
	created, _ := useCase.CreateUser(createReq)

	// Update the user
	newFullName := "Updated Name"
	newEmail := "updated@example.com"
	updateReq := dto.UpdateUserRequest{
		FullName: &newFullName,
		Email:    &newEmail,
	}

	updated, err := useCase.UpdateUser(created.ID, updateReq)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if updated.FullName != newFullName {
		t.Errorf("Expected full name %s, got %s", newFullName, updated.FullName)
	}

	if updated.Email != newEmail {
		t.Errorf("Expected email %s, got %s", newEmail, updated.Email)
	}
}

// TestDeleteUser_Success tests successful user deletion
func TestDeleteUser_Success(t *testing.T) {
	mockRepo := NewMockUserRepository()
	useCase := NewUserUseCase(mockRepo)

	// Create a user
	createReq := dto.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
		FullName: "Test User",
	}
	created, _ := useCase.CreateUser(createReq)

	// Delete the user
	err := useCase.DeleteUser(created.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify user is deleted
	_, err = useCase.GetUser(created.ID)
	if err == nil {
		t.Error("Expected error when getting deleted user")
	}
}

// TestLogin_Success tests successful login
func TestLogin_Success(t *testing.T) {
	mockRepo := NewMockUserRepository()
	useCase := NewUserUseCase(mockRepo)

	// Create a user
	createReq := dto.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
		FullName: "Test User",
	}
	useCase.CreateUser(createReq)

	// Login
	loginReq := dto.LoginRequest{
		Username: "testuser",
		Password: "password123",
	}

	response, err := useCase.Login(loginReq)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("Expected login response")
	}

	if response.Token == "" {
		t.Error("Expected token to be generated")
	}

	if response.User.Username != "testuser" {
		t.Errorf("Expected username testuser, got %s", response.User.Username)
	}
}

// TestLogin_InvalidPassword tests login with wrong password
func TestLogin_InvalidPassword(t *testing.T) {
	mockRepo := NewMockUserRepository()
	useCase := NewUserUseCase(mockRepo)

	// Create a user
	createReq := dto.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
		FullName: "Test User",
	}
	useCase.CreateUser(createReq)

	// Login with wrong password
	loginReq := dto.LoginRequest{
		Username: "testuser",
		Password: "wrongpassword",
	}

	_, err := useCase.Login(loginReq)
	if err == nil {
		t.Error("Expected error for wrong password")
	}
}

// TestLogin_UserNotFound tests login with non-existent user
func TestLogin_UserNotFound(t *testing.T) {
	mockRepo := NewMockUserRepository()
	useCase := NewUserUseCase(mockRepo)

	loginReq := dto.LoginRequest{
		Username: "nonexistent",
		Password: "password123",
	}

	_, err := useCase.Login(loginReq)
	if err == nil {
		t.Error("Expected error for non-existent user")
	}
}
