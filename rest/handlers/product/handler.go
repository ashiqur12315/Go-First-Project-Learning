package product

import "go-first-project/rest/middleware"

// Handler holds dependencies for product HTTP handlers.
type Handler struct {
	auth *middleware.Auth
}

// NewHandler creates a new product Handler instance with injected auth middleware.
func NewHandler(auth *middleware.Auth) *Handler {
	return &Handler{
		auth: auth,
	}
}
