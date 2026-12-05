package product

import (
	"net/http"

	"go-first-project/rest/middleware"
)

// RegisterRoutes registers all product endpoints onto the provided ServeMux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux, manager *middleware.Manager) {
	// Public Product REST API endpoints
	mux.Handle("GET /products", http.HandlerFunc(h.GetAllProducts))
	mux.Handle("GET /products/{id}", http.HandlerFunc(h.GetProductByID))

	// Protected Product REST API endpoints (require valid JWT)
	mux.Handle("POST /products", manager.With(http.HandlerFunc(h.CreateProduct), h.auth.Authenticate))
	mux.Handle("PUT /products/{id}", manager.With(http.HandlerFunc(h.UpdateProduct), h.auth.Authenticate))
	mux.Handle("PATCH /products/{id}", manager.With(http.HandlerFunc(h.PatchProduct), h.auth.Authenticate))
	mux.Handle("DELETE /products/{id}", manager.With(http.HandlerFunc(h.DeleteProduct), h.auth.Authenticate))
}
