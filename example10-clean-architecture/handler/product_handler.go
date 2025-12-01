package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/harryosmar/go-training/example10-clean-architecture/dto"
	"github.com/harryosmar/go-training/example10-clean-architecture/usecase"
)

// ProductHandler handles HTTP requests for product operations
type ProductHandler struct {
	productUseCase *usecase.ProductUseCase
}

// NewProductHandler creates a new product handler
func NewProductHandler(productUseCase *usecase.ProductUseCase) *ProductHandler {
	return &ProductHandler{
		productUseCase: productUseCase,
	}
}

// CreateProduct handles POST /products
func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.respondError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
		return
	}

	var req dto.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body", nil)
		return
	}

	ctx := r.Context()
	product, err := h.productUseCase.CreateProduct(ctx, req)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "CREATE_FAILED", err.Error(), nil)
		return
	}

	h.respondSuccess(w, http.StatusCreated, product, "Product created successfully")
}

// GetProduct handles GET /products/{id}
func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.respondError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		h.respondError(w, http.StatusBadRequest, "MISSING_ID", "Product ID is required", nil)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "INVALID_ID", "Invalid product ID", nil)
		return
	}

	ctx := r.Context()
	product, err := h.productUseCase.GetProduct(ctx, id)
	if err != nil {
		h.respondError(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", err.Error(), nil)
		return
	}

	h.respondSuccess(w, http.StatusOK, product, "")
}

// UpdateProduct handles PUT /products/{id}
func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		h.respondError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		h.respondError(w, http.StatusBadRequest, "MISSING_ID", "Product ID is required", nil)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "INVALID_ID", "Invalid product ID", nil)
		return
	}

	var req dto.UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body", nil)
		return
	}

	ctx := r.Context()
	product, err := h.productUseCase.UpdateProduct(ctx, id, req)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "UPDATE_FAILED", err.Error(), nil)
		return
	}

	h.respondSuccess(w, http.StatusOK, product, "Product updated successfully")
}

// DeleteProduct handles DELETE /products/{id}
func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		h.respondError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		h.respondError(w, http.StatusBadRequest, "MISSING_ID", "Product ID is required", nil)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "INVALID_ID", "Invalid product ID", nil)
		return
	}

	ctx := r.Context()
	err = h.productUseCase.DeleteProduct(ctx, id)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "DELETE_FAILED", err.Error(), nil)
		return
	}

	h.respondSuccess(w, http.StatusOK, nil, "Product deleted successfully")
}

// ListProducts handles GET /products
func (h *ProductHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.respondError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
		return
	}

	req := dto.ListProductsRequest{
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

	if categoryIDStr := r.URL.Query().Get("category_id"); categoryIDStr != "" {
		if categoryID, err := strconv.Atoi(categoryIDStr); err == nil {
			req.CategoryID = &categoryID
		}
	}

	if minPriceStr := r.URL.Query().Get("min_price"); minPriceStr != "" {
		if minPrice, err := strconv.ParseFloat(minPriceStr, 64); err == nil {
			req.MinPrice = &minPrice
		}
	}

	if maxPriceStr := r.URL.Query().Get("max_price"); maxPriceStr != "" {
		if maxPrice, err := strconv.ParseFloat(maxPriceStr, 64); err == nil {
			req.MaxPrice = &maxPrice
		}
	}

	if search := r.URL.Query().Get("search"); search != "" {
		req.Search = search
	}

	ctx := r.Context()
	response, err := h.productUseCase.ListProducts(ctx, req)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "LIST_FAILED", err.Error(), nil)
		return
	}

	h.respondSuccess(w, http.StatusOK, response, "")
}

// ===== HELPER METHODS =====

func (h *ProductHandler) respondSuccess(w http.ResponseWriter, statusCode int, data interface{}, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := dto.SuccessResponse(data, message)
	json.NewEncoder(w).Encode(response)
}

func (h *ProductHandler) respondError(w http.ResponseWriter, statusCode int, code, message string, details map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := dto.ErrorResponse(code, message, details)
	json.NewEncoder(w).Encode(response)
}

// RegisterRoutes registers all product routes
func (h *ProductHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.ListProducts(w, r)
		case http.MethodPost:
			h.CreateProduct(w, r)
		default:
			h.respondError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
		}
	})

	mux.HandleFunc("/products/detail", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.GetProduct(w, r)
		case http.MethodPut:
			h.UpdateProduct(w, r)
		case http.MethodDelete:
			h.DeleteProduct(w, r)
		default:
			h.respondError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", nil)
		}
	})
}
