package repo

import (
	"errors"
	"sync"

	"go-first-project/models"
)

// ErrProductNotFound is returned when a requested product does not exist.
var ErrProductNotFound = errors.New("product not found")

// ProductRepo defines the persistence contract for products.
type ProductRepo interface {
	Create(p models.Product) (models.Product, error)
	Get(id int) (*models.Product, error)
	List() ([]models.Product, error)
	Update(id int, p models.Product) (*models.Product, error)
	Patch(id int, input models.UpdateProductInput) (*models.Product, error)
	Delete(id int) error
}

// productRepo is an in-memory implementation of ProductRepo.
type productRepo struct {
	mu       sync.RWMutex
	products []models.Product
	nextID   int
}

// NewProductRepo creates a new in-memory ProductRepo seeded with initial products.
func NewProductRepo() ProductRepo {
	return &productRepo{
		products: []models.Product{
			{
				ID:          1,
				Name:        "Mechanical Keyboard",
				Description: "RGB mechanical gaming keyboard with blue switches",
				Price:       79.99,
				Stock:       25,
			},
			{
				ID:          2,
				Name:        "Wireless Mouse",
				Description: "Ergonomic 2.4GHz wireless mouse with adjustable DPI",
				Price:       29.99,
				Stock:       50,
			},
			{
				ID:          3,
				Name:        "Gaming Monitor",
				Description: "27-inch 144Hz IPS display with 1ms response time",
				Price:       199.99,
				Stock:       15,
			},
		},
		nextID: 4,
	}
}

func (r *productRepo) List() ([]models.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]models.Product, len(r.products))
	copy(result, r.products)
	return result, nil
}

func (r *productRepo) Get(id int) (*models.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, p := range r.products {
		if p.ID == id {
			found := p
			return &found, nil
		}
	}
	return nil, ErrProductNotFound
}

func (r *productRepo) Create(p models.Product) (models.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p.ID = r.nextID
	r.nextID++
	r.products = append(r.products, p)
	return p, nil
}

func (r *productRepo) Update(id int, p models.Product) (*models.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, existing := range r.products {
		if existing.ID == id {
			p.ID = id
			r.products[i] = p
			updated := r.products[i]
			return &updated, nil
		}
	}
	return nil, ErrProductNotFound
}

func (r *productRepo) Patch(id int, input models.UpdateProductInput) (*models.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, p := range r.products {
		if p.ID == id {
			if input.Name != nil {
				r.products[i].Name = *input.Name
			}
			if input.Description != nil {
				r.products[i].Description = *input.Description
			}
			if input.Price != nil {
				r.products[i].Price = *input.Price
			}
			if input.Stock != nil {
				r.products[i].Stock = *input.Stock
			}
			patched := r.products[i]
			return &patched, nil
		}
	}
	return nil, ErrProductNotFound
}

func (r *productRepo) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, p := range r.products {
		if p.ID == id {
			r.products = append(r.products[:i], r.products[i+1:]...)
			return nil
		}
	}
	return ErrProductNotFound
}
