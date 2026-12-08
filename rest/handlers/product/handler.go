package product

import (
	"go-first-project/repo"
	"go-first-project/rest/middleware"
)

// Handler holds dependencies for product HTTP handlers.
type Handler struct {
	auth        *middleware.Auth
	productRepo repo.ProductRepo
}

// NewHandler creates a new product Handler instance with injected auth middleware and repository.
func NewHandler(auth *middleware.Auth, productRepo repo.ProductRepo) *Handler {
	return &Handler{
		auth:        auth,
		productRepo: productRepo,
	}
}
