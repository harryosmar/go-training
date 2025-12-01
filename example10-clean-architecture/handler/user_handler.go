package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/harryosmar/go-training/example10-clean-architecture/dto"
	"github.com/harryosmar/go-training/example10-clean-architecture/usecase"
)

// UserHandler handles HTTP requests for user operations
// Responsibilities:
// - Parse and validate HTTP requests
// - Call appropriate use case methods
// - Format and return HTTP responses
type UserHandler struct {
	userUseCase usecase.UserUseCaseInterface
}

// NewUserHandler creates a new user handler
func NewUserHandler(userUseCase usecase.UserUseCaseInterface) *UserHandler {
	return &UserHandler{
		userUseCase: userUseCase,
	}
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	// Only accept POST method
	if r.Method != http.MethodPost {
		h.respondError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
		return
	}

	// Parse request body
	var req dto.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body", nil)
		return
	}

	// Call use case
	ctx := r.Context()
	user, err := h.userUseCase.CreateUser(ctx, req)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "CREATE_FAILED", err.Error(), nil)
		return
	}

	// Return success response
	h.respondSuccess(w, http.StatusCreated, user, "User created successfully")
}

// GetUser handles GET /users/{id}
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	// Only accept GET method
	if r.Method != http.MethodGet {
		h.respondError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
		return
	}

	// Extract ID from URL (simplified - in production use a router like gorilla/mux)
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		h.respondError(w, http.StatusBadRequest, "MISSING_ID", "User ID is required", nil)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "INVALID_ID", "Invalid user ID", nil)
		return
	}

	// Get user by ID
	ctx := r.Context()
	user, err := h.userUseCase.GetUser(ctx, id)
	if err != nil {
		h.respondError(w, http.StatusNotFound, "USER_NOT_FOUND", err.Error(), nil)
		return
	}

	// Return success response
	h.respondSuccess(w, http.StatusOK, user, "")
}

// UpdateUser handles PUT /users/{id}
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	// Only accept PUT method
	if r.Method != http.MethodPut {
		h.respondError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
		return
	}

	// Extract ID
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		h.respondError(w, http.StatusBadRequest, "MISSING_ID", "User ID is required", nil)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "INVALID_ID", "Invalid user ID", nil)
		return
	}

	// Parse request body
	var req dto.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body", nil)
		return
	}

	// Call use case
	ctx := r.Context()
	user, err := h.userUseCase.UpdateUser(ctx, id, req)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "UPDATE_FAILED", err.Error(), nil)
		return
	}

	// Return success response
	h.respondSuccess(w, http.StatusOK, user, "User updated successfully")
}

// DeleteUser handles DELETE /users/{id}
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	// Only accept DELETE method
	if r.Method != http.MethodDelete {
		h.respondError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
		return
	}

	// Extract ID
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		h.respondError(w, http.StatusBadRequest, "MISSING_ID", "User ID is required", nil)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "INVALID_ID", "Invalid user ID", nil)
		return
	}

	// Call use case
	ctx := r.Context()
	err = h.userUseCase.DeleteUser(ctx, id)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "DELETE_FAILED", err.Error(), nil)
		return
	}

	// Return success response
	h.respondSuccess(w, http.StatusOK, nil, "User deleted successfully")
}

// ListUsers handles GET /users
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	// Only accept GET method
	if r.Method != http.MethodGet {
		h.respondError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
		return
	}

	// Parse query parameters
	req := dto.ListUsersRequest{
		Page:     1,
		PageSize: 10,
	}

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil {
			req.Page = page
		}
	}

	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil {
			req.PageSize = pageSize
		}
	}

	if search := r.URL.Query().Get("search"); search != "" {
		req.Search = search
	}

	if isActiveStr := r.URL.Query().Get("is_active"); isActiveStr != "" {
		if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
			req.IsActive = &isActive
		}
	}

	// Call use case
	ctx := r.Context()
	response, err := h.userUseCase.ListUsers(ctx, req)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "LIST_FAILED", err.Error(), nil)
		return
	}

	// Return success response
	h.respondSuccess(w, http.StatusOK, response, "")
}

// Login handles POST /login
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	// Only accept POST method
	if r.Method != http.MethodPost {
		h.respondError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
		return
	}

	// Parse request body
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body", nil)
		return
	}

	// Call use case
	ctx := r.Context()
	response, err := h.userUseCase.Login(ctx, req)
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "LOGIN_FAILED", err.Error(), nil)
		return
	}

	// Return success response
	h.respondSuccess(w, http.StatusOK, response, "Login successful")
}

// ===== HELPER METHODS =====

// respondSuccess sends a success response
func (h *UserHandler) respondSuccess(w http.ResponseWriter, statusCode int, data interface{}, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := dto.SuccessResponse(data, message)
	json.NewEncoder(w).Encode(response)
}

// respondError sends an error response
func (h *UserHandler) respondError(w http.ResponseWriter, statusCode int, code, message string, details map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := dto.ErrorResponse(code, message, details)
	json.NewEncoder(w).Encode(response)
}

// ===== ROUTE REGISTRATION =====

// RegisterRoutes registers all user routes
func (h *UserHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.ListUsers(w, r)
		case http.MethodPost:
			h.CreateUser(w, r)
		default:
			h.respondError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
		}
	})

	mux.HandleFunc("/users/detail", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.GetUser(w, r)
		case http.MethodPut:
			h.UpdateUser(w, r)
		case http.MethodDelete:
			h.DeleteUser(w, r)
		default:
			h.respondError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
		}
	})

	mux.HandleFunc("/login", h.Login)
}

// LogRequest is a simple logging middleware
func LogRequest(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("[%s] %s %s\n", r.Method, r.URL.Path, r.RemoteAddr)
		next(w, r)
	}
}
