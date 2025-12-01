package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/harryosmar/go-training/example10-clean-architecture/dto"
)

// MockUserUseCase is a mock implementation of UserUseCase for testing
type MockUserUseCase struct {
	createUserFunc func(req dto.CreateUserRequest) (*dto.UserResponse, error)
	getUserFunc    func(id int) (*dto.UserResponse, error)
	updateUserFunc func(id int, req dto.UpdateUserRequest) (*dto.UserResponse, error)
	deleteUserFunc func(id int) error
	listUsersFunc  func(req dto.ListUsersRequest) (*dto.ListUsersResponse, error)
	loginFunc      func(req dto.LoginRequest) (*dto.LoginResponse, error)
}

func (m *MockUserUseCase) CreateUser(req dto.CreateUserRequest) (*dto.UserResponse, error) {
	if m.createUserFunc != nil {
		return m.createUserFunc(req)
	}
	return nil, errors.New("not implemented")
}

func (m *MockUserUseCase) GetUser(id int) (*dto.UserResponse, error) {
	if m.getUserFunc != nil {
		return m.getUserFunc(id)
	}
	return nil, errors.New("not implemented")
}

func (m *MockUserUseCase) UpdateUser(id int, req dto.UpdateUserRequest) (*dto.UserResponse, error) {
	if m.updateUserFunc != nil {
		return m.updateUserFunc(id, req)
	}
	return nil, errors.New("not implemented")
}

func (m *MockUserUseCase) DeleteUser(id int) error {
	if m.deleteUserFunc != nil {
		return m.deleteUserFunc(id)
	}
	return errors.New("not implemented")
}

func (m *MockUserUseCase) ListUsers(req dto.ListUsersRequest) (*dto.ListUsersResponse, error) {
	if m.listUsersFunc != nil {
		return m.listUsersFunc(req)
	}
	return nil, errors.New("not implemented")
}

func (m *MockUserUseCase) Login(req dto.LoginRequest) (*dto.LoginResponse, error) {
	if m.loginFunc != nil {
		return m.loginFunc(req)
	}
	return nil, errors.New("not implemented")
}

// TestCreateUser_Success tests successful user creation via HTTP
func TestCreateUser_Success(t *testing.T) {
	mockUseCase := &MockUserUseCase{
		createUserFunc: func(req dto.CreateUserRequest) (*dto.UserResponse, error) {
			return &dto.UserResponse{
				ID:       1,
				Username: req.Username,
				Email:    req.Email,
				FullName: req.FullName,
				IsActive: true,
			}, nil
		},
	}

	handler := NewUserHandler(mockUseCase)

	reqBody := dto.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
		FullName: "Test User",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateUser(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var response dto.APIResponse
	json.NewDecoder(w.Body).Decode(&response)

	if !response.Success {
		t.Error("Expected success to be true")
	}
}

// TestCreateUser_InvalidJSON tests handling of invalid JSON
func TestCreateUser_InvalidJSON(t *testing.T) {
	mockUseCase := &MockUserUseCase{}
	handler := NewUserHandler(mockUseCase)

	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateUser(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// TestCreateUser_UseCaseError tests handling of use case errors
func TestCreateUser_UseCaseError(t *testing.T) {
	mockUseCase := &MockUserUseCase{
		createUserFunc: func(req dto.CreateUserRequest) (*dto.UserResponse, error) {
			return nil, errors.New("username already exists")
		},
	}

	handler := NewUserHandler(mockUseCase)

	reqBody := dto.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
		FullName: "Test User",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateUser(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var response dto.APIResponse
	json.NewDecoder(w.Body).Decode(&response)

	if response.Success {
		t.Error("Expected success to be false")
	}
}

// TestCreateUser_WrongMethod tests handling of wrong HTTP method
func TestCreateUser_WrongMethod(t *testing.T) {
	mockUseCase := &MockUserUseCase{}
	handler := NewUserHandler(mockUseCase)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	handler.CreateUser(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

// TestGetUser_Success tests successful user retrieval
func TestGetUser_Success(t *testing.T) {
	mockUseCase := &MockUserUseCase{
		getUserFunc: func(id int) (*dto.UserResponse, error) {
			return &dto.UserResponse{
				ID:       id,
				Username: "testuser",
				Email:    "test@example.com",
				FullName: "Test User",
				IsActive: true,
			}, nil
		},
	}

	handler := NewUserHandler(mockUseCase)

	req := httptest.NewRequest(http.MethodGet, "/users/detail?id=1", nil)
	w := httptest.NewRecorder()

	handler.GetUser(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response dto.APIResponse
	json.NewDecoder(w.Body).Decode(&response)

	if !response.Success {
		t.Error("Expected success to be true")
	}
}

// TestGetUser_MissingID tests handling of missing ID parameter
func TestGetUser_MissingID(t *testing.T) {
	mockUseCase := &MockUserUseCase{}
	handler := NewUserHandler(mockUseCase)

	req := httptest.NewRequest(http.MethodGet, "/users/detail", nil)
	w := httptest.NewRecorder()

	handler.GetUser(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// TestGetUser_InvalidID tests handling of invalid ID format
func TestGetUser_InvalidID(t *testing.T) {
	mockUseCase := &MockUserUseCase{}
	handler := NewUserHandler(mockUseCase)

	req := httptest.NewRequest(http.MethodGet, "/users/detail?id=invalid", nil)
	w := httptest.NewRecorder()

	handler.GetUser(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// TestGetUser_NotFound tests handling of user not found
func TestGetUser_NotFound(t *testing.T) {
	mockUseCase := &MockUserUseCase{
		getUserFunc: func(id int) (*dto.UserResponse, error) {
			return nil, errors.New("user not found")
		},
	}

	handler := NewUserHandler(mockUseCase)

	req := httptest.NewRequest(http.MethodGet, "/users/detail?id=9999", nil)
	w := httptest.NewRecorder()

	handler.GetUser(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

// TestUpdateUser_Success tests successful user update
func TestUpdateUser_Success(t *testing.T) {
	mockUseCase := &MockUserUseCase{
		updateUserFunc: func(id int, req dto.UpdateUserRequest) (*dto.UserResponse, error) {
			return &dto.UserResponse{
				ID:       id,
				Username: "testuser",
				Email:    *req.Email,
				FullName: *req.FullName,
				IsActive: true,
			}, nil
		},
	}

	handler := NewUserHandler(mockUseCase)

	newName := "Updated Name"
	newEmail := "updated@example.com"
	reqBody := dto.UpdateUserRequest{
		FullName: &newName,
		Email:    &newEmail,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/users/detail?id=1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.UpdateUser(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}

// TestDeleteUser_Success tests successful user deletion
func TestDeleteUser_Success(t *testing.T) {
	mockUseCase := &MockUserUseCase{
		deleteUserFunc: func(id int) error {
			return nil
		},
	}

	handler := NewUserHandler(mockUseCase)

	req := httptest.NewRequest(http.MethodDelete, "/users/detail?id=1", nil)
	w := httptest.NewRecorder()

	handler.DeleteUser(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}

// TestListUsers_Success tests successful user listing
func TestListUsers_Success(t *testing.T) {
	mockUseCase := &MockUserUseCase{
		listUsersFunc: func(req dto.ListUsersRequest) (*dto.ListUsersResponse, error) {
			return &dto.ListUsersResponse{
				Users: []dto.UserResponse{
					{ID: 1, Username: "user1", Email: "user1@example.com"},
					{ID: 2, Username: "user2", Email: "user2@example.com"},
				},
				TotalCount: 2,
				Page:       1,
				PageSize:   10,
				TotalPages: 1,
			}, nil
		},
	}

	handler := NewUserHandler(mockUseCase)

	req := httptest.NewRequest(http.MethodGet, "/users?page=1&page_size=10", nil)
	w := httptest.NewRecorder()

	handler.ListUsers(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response dto.APIResponse
	json.NewDecoder(w.Body).Decode(&response)

	if !response.Success {
		t.Error("Expected success to be true")
	}
}

// TestLogin_Success tests successful login
func TestLogin_Success(t *testing.T) {
	mockUseCase := &MockUserUseCase{
		loginFunc: func(req dto.LoginRequest) (*dto.LoginResponse, error) {
			return &dto.LoginResponse{
				Token: "test_token_123",
				User: dto.UserResponse{
					ID:       1,
					Username: req.Username,
					Email:    "test@example.com",
				},
			}, nil
		},
	}

	handler := NewUserHandler(mockUseCase)

	reqBody := dto.LoginRequest{
		Username: "testuser",
		Password: "password123",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response dto.APIResponse
	json.NewDecoder(w.Body).Decode(&response)

	if !response.Success {
		t.Error("Expected success to be true")
	}
}

// TestLogin_InvalidCredentials tests login with invalid credentials
func TestLogin_InvalidCredentials(t *testing.T) {
	mockUseCase := &MockUserUseCase{
		loginFunc: func(req dto.LoginRequest) (*dto.LoginResponse, error) {
			return nil, errors.New("invalid username or password")
		},
	}

	handler := NewUserHandler(mockUseCase)

	reqBody := dto.LoginRequest{
		Username: "testuser",
		Password: "wrongpassword",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}
