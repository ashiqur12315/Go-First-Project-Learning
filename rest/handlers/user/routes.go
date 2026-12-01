package user

import (
	"net/http"

	"go-first-project/rest/middleware"
)

// RegisterRoutes registers all user endpoints onto the provided ServeMux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux, manager *middleware.Manager) {
	mux.Handle("POST /users", http.HandlerFunc(h.CreateUser))
	mux.Handle("POST /login", http.HandlerFunc(h.Login))
}
