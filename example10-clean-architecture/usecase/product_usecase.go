package usecase

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/harryosmar/go-training/example10-clean-architecture/dto"
	"github.com/harryosmar/go-training/example10-clean-architecture/entity"
	"github.com/harryosmar/go-training/example10-clean-architecture/repository"
)

// ProductUseCase contains business logic for product operations
type ProductUseCase struct {
	productRepo repository.ProductRepository
}

// NewProductUseCase creates a new product use case
func NewProductUseCase(productRepo repository.ProductRepository) *ProductUseCase {
	return &ProductUseCase{
		productRepo: productRepo,
	}
}

// CreateProduct handles the business logic for creating a new product
func (uc *ProductUseCase) CreateProduct(ctx context.Context, req dto.CreateProductRequest) (*dto.ProductResponse, error) {
	// Business validation
	if err := uc.validateCreateProductRequest(req); err != nil {
		return nil, err
	}

	// Create entity
	product := &entity.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		CategoryID:  req.CategoryID,
	}

	// Save to repository
	if err := uc.productRepo.Create(ctx, product); err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	// Convert to response DTO
	return uc.entityToResponse(product), nil
}

// GetProduct retrieves a product by ID
func (uc *ProductUseCase) GetProduct(ctx context.Context, id int) (*dto.ProductResponse, error) {
	if id <= 0 {
		return nil, errors.New("invalid product ID")
	}

	product, err := uc.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("product not found: %w", err)
	}

	return uc.entityToResponse(product), nil
}

// UpdateProduct handles the business logic for updating product information
func (uc *ProductUseCase) UpdateProduct(ctx context.Context, id int, req dto.UpdateProductRequest) (*dto.ProductResponse, error) {
	if id <= 0 {
		return nil, errors.New("invalid product ID")
	}

	// Get existing product
	product, err := uc.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("product not found: %w", err)
	}

	// Apply updates
	if req.Name != nil {
		if err := uc.validateProductName(*req.Name); err != nil {
			return nil, err
		}
		product.Name = *req.Name
	}

	if req.Description != nil {
		product.Description = *req.Description
	}

	if req.Price != nil {
		if *req.Price <= 0 {
			return nil, errors.New("price must be greater than 0")
		}
		product.Price = *req.Price
	}

	if req.Stock != nil {
		if *req.Stock < 0 {
			return nil, errors.New("stock cannot be negative")
		}
		product.Stock = *req.Stock
	}

	// Save changes
	if err := uc.productRepo.Update(ctx, product); err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	return uc.entityToResponse(product), nil
}

// DeleteProduct handles the business logic for deleting a product
func (uc *ProductUseCase) DeleteProduct(ctx context.Context, id int) error {
	if id <= 0 {
		return errors.New("invalid product ID")
	}

	// Check if product exists
	if _, err := uc.productRepo.GetByID(ctx, id); err != nil {
		return fmt.Errorf("product not found: %w", err)
	}

	// Business rule: Could check if product is in active orders, etc.

	if err := uc.productRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	return nil
}

// ListProducts retrieves a paginated list of products
func (uc *ProductUseCase) ListProducts(ctx context.Context, req dto.ListProductsRequest) (*dto.ListProductsResponse, error) {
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

	// Validate price range
	if req.MinPrice != nil && *req.MinPrice < 0 {
		return nil, errors.New("minimum price cannot be negative")
	}
	if req.MaxPrice != nil && *req.MaxPrice < 0 {
		return nil, errors.New("maximum price cannot be negative")
	}
	if req.MinPrice != nil && req.MaxPrice != nil && *req.MinPrice > *req.MaxPrice {
		return nil, errors.New("minimum price cannot be greater than maximum price")
	}

	// Calculate offset
	offset := (req.Page - 1) * req.PageSize

	// Get products from repository
	products, totalCount, err := uc.productRepo.List(ctx, req.PageSize, offset, req.CategoryID, req.MinPrice, req.MaxPrice, req.Search)
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}

	// Convert to response DTOs
	productResponses := make([]dto.ProductResponse, len(products))
	for i, product := range products {
		productResponses[i] = *uc.entityToResponse(&product)
	}

	// Calculate total pages
	totalPages := int(math.Ceil(float64(totalCount) / float64(req.PageSize)))

	return &dto.ListProductsResponse{
		Products:   productResponses,
		TotalCount: totalCount,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// ===== PRIVATE HELPER METHODS =====

// validateCreateProductRequest validates the create product request
func (uc *ProductUseCase) validateCreateProductRequest(req dto.CreateProductRequest) error {
	if err := uc.validateProductName(req.Name); err != nil {
		return err
	}
	if req.Description == "" {
		return errors.New("description is required")
	}
	if req.Price <= 0 {
		return errors.New("price must be greater than 0")
	}
	if req.Stock < 0 {
		return errors.New("stock cannot be negative")
	}
	if req.CategoryID <= 0 {
		return errors.New("valid category ID is required")
	}
	return nil
}

// validateProductName validates product name
func (uc *ProductUseCase) validateProductName(name string) error {
	if len(name) < 3 {
		return errors.New("product name must be at least 3 characters")
	}
	if len(name) > 200 {
		return errors.New("product name must not exceed 200 characters")
	}
	return nil
}

// entityToResponse converts entity to response DTO
func (uc *ProductUseCase) entityToResponse(product *entity.Product) *dto.ProductResponse {
	return &dto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		CategoryID:  product.CategoryID,
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	}
}
