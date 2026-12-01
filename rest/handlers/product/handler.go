package product

import "go-first-project/rest/middleware"

// Handler holds dependencies for product HTTP handlers.
type Handler struct {
	middlewares *middleware.Middlewares
}

// NewHandler creates a new product Handler instance with injected middlewares.
func NewHandler(middlewares *middleware.Middlewares) *Handler {
	return &Handler{
		middlewares: middlewares,
	}
}
