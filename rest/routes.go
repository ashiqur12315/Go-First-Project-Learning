package rest

import (
	"fmt"
	"net/http"

	"go-first-project/config"
	"go-first-project/rest/handlers"
	"go-first-project/rest/middleware"
)

// RegisterRoutes registers all endpoints onto the provided ServeMux.
// It accepts mux, manager, and cfg so route-specific handlers and middlewares
// have access to router, chaining, and application configuration.
func RegisterRoutes(mux *http.ServeMux, manager *middleware.Manager, cfg *config.Config) {
	authMiddleware := middleware.AuthMiddleware(cfg)

	// Hello test endpoint
	mux.Handle("GET /hello", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello, World!")
	}))

	// Public Product REST API endpoints
	mux.Handle("GET /products", http.HandlerFunc(handlers.GetAllProducts))
	mux.Handle("GET /products/{id}", http.HandlerFunc(handlers.GetProductByID))

	// Protected Product REST API endpoints (require valid JWT)
	mux.Handle("POST /products", manager.With(http.HandlerFunc(handlers.CreateProduct), authMiddleware))
	mux.Handle("PUT /products/{id}", manager.With(http.HandlerFunc(handlers.UpdateProduct), authMiddleware))
	mux.Handle("PATCH /products/{id}", manager.With(http.HandlerFunc(handlers.PatchProduct), authMiddleware))
	mux.Handle("DELETE /products/{id}", manager.With(http.HandlerFunc(handlers.DeleteProduct), authMiddleware))

	// User REST API endpoints
	mux.Handle("POST /users", http.HandlerFunc(handlers.CreateUser))
	mux.Handle("POST /login", handlers.Login(cfg))
}
