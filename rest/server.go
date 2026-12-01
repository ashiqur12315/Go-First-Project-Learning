package rest

import (
	"fmt"
	"net/http"

	"go-first-project/config"
	"go-first-project/rest/handlers/product"
	"go-first-project/rest/handlers/user"
	"go-first-project/rest/middleware"
)

// Server holds the injected configuration and HTTP handler dependencies for the REST API.
type Server struct {
	cnf            *config.Config
	productHandler *product.Handler
	userHandler    *user.Handler
}

// NewServer constructs a Server with its injected configuration and domain handlers.
func NewServer(
	cnf *config.Config,
	productHandler *product.Handler,
	userHandler *user.Handler,
) *Server {
	return &Server{
		cnf:            cnf,
		productHandler: productHandler,
		userHandler:    userHandler,
	}
}

// Handler configures the router, global middlewares, and domain routes,
// returning the wrapped root http.Handler.
func (server *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	manager := middleware.NewManager()

	// 1. Configure global middlewares
	// Execution flow: Incoming Request -> LoggerMiddleware -> CorsMiddleware -> Mux -> Handlers
	manager.Use(
		middleware.LoggerMiddleware,
		middleware.CorsMiddleware,
	)

	// 2. Register all REST API endpoints directly via injected handlers
	server.productHandler.RegisterRoutes(mux, manager)
	server.userHandler.RegisterRoutes(mux, manager)

	// 3. Wrap the router with all registered middlewares
	return manager.Wrap(mux)
}

// Start initializes the HTTP handler chain and starts the server
// using the injected configuration.
func (server *Server) Start() {
	rootHandler := server.Handler()

	addr := ":" + server.cnf.Port
	fmt.Printf("Server is running on http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, rootHandler); err != nil {
		fmt.Println("Error starting server:", err)
	}
}
