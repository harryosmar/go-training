package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/harryosmar/go-training/example10-clean-architecture/entity"
)

// ProductRepository defines the interface for product data access
type ProductRepository interface {
	Create(ctx context.Context, product *entity.Product) error
	GetByID(ctx context.Context, id int) (*entity.Product, error)
	Update(ctx context.Context, product *entity.Product) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, limit, offset int, categoryID *int, minPrice, maxPrice *float64, search string) ([]entity.Product, int, error)
	UpdateStock(ctx context.Context, id int, quantity int) error
}

// InMemoryProductRepository is an in-memory implementation of ProductRepository
type InMemoryProductRepository struct {
	products map[int]*entity.Product
	nextID   int
}

// NewInMemoryProductRepository creates a new in-memory product repository
func NewInMemoryProductRepository() *InMemoryProductRepository {
	return &InMemoryProductRepository{
		products: make(map[int]*entity.Product),
		nextID:   1,
	}
}

// Create adds a new product to the repository
func (r *InMemoryProductRepository) Create(ctx context.Context, product *entity.Product) error {
	if product == nil {
		return errors.New("product cannot be nil")
	}

	// Assign ID and timestamps
	product.ID = r.nextID
	r.nextID++
	product.CreatedAt = time.Now()
	product.UpdatedAt = time.Now()

	// Store product
	r.products[product.ID] = product
	return nil
}

// GetByID retrieves a product by ID
func (r *InMemoryProductRepository) GetByID(ctx context.Context, id int) (*entity.Product, error) {
	product, exists := r.products[id]
	if !exists {
		return nil, fmt.Errorf("product with ID %d not found", id)
	}
	return product, nil
}

// Update modifies an existing product
func (r *InMemoryProductRepository) Update(ctx context.Context, product *entity.Product) error {
	if product == nil {
		return errors.New("product cannot be nil")
	}

	existing, exists := r.products[product.ID]
	if !exists {
		return fmt.Errorf("product with ID %d not found", product.ID)
	}

	// Preserve created timestamp
	product.CreatedAt = existing.CreatedAt
	product.UpdatedAt = time.Now()

	r.products[product.ID] = product
	return nil
}

// Delete removes a product from the repository
func (r *InMemoryProductRepository) Delete(ctx context.Context, id int) error {
	if _, exists := r.products[id]; !exists {
		return fmt.Errorf("product with ID %d not found", id)
	}
	delete(r.products, id)
	return nil
}

// List retrieves products with pagination and filtering
func (r *InMemoryProductRepository) List(ctx context.Context, limit, offset int, categoryID *int, minPrice, maxPrice *float64, search string) ([]entity.Product, int, error) {
	var filtered []entity.Product

	// Filter products
	for _, product := range r.products {
		// Filter by category if specified
		if categoryID != nil && product.CategoryID != *categoryID {
			continue
		}

		// Filter by price range if specified
		if minPrice != nil && product.Price < *minPrice {
			continue
		}
		if maxPrice != nil && product.Price > *maxPrice {
			continue
		}

		// Filter by search term if specified
		if search != "" {
			searchLower := strings.ToLower(search)
			if !strings.Contains(strings.ToLower(product.Name), searchLower) &&
				!strings.Contains(strings.ToLower(product.Description), searchLower) {
				continue
			}
		}

		filtered = append(filtered, *product)
	}

	totalCount := len(filtered)

	// Apply pagination
	start := offset
	end := offset + limit

	if start > len(filtered) {
		return []entity.Product{}, totalCount, nil
	}

	if end > len(filtered) {
		end = len(filtered)
	}

	return filtered[start:end], totalCount, nil
}

// UpdateStock updates the stock quantity of a product
func (r *InMemoryProductRepository) UpdateStock(ctx context.Context, id int, quantity int) error {
	product, exists := r.products[id]
	if !exists {
		return fmt.Errorf("product with ID %d not found", id)
	}

	newStock := product.Stock + quantity
	if newStock < 0 {
		return fmt.Errorf("insufficient stock: current=%d, requested=%d", product.Stock, -quantity)
	}

	product.Stock = newStock
	product.UpdatedAt = time.Now()
	return nil
}
