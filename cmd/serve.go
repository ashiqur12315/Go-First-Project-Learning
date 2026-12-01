package cmd

import (
	"go-first-project/config"
	"go-first-project/rest"
	"go-first-project/rest/handlers/product"
	"go-first-project/rest/handlers/user"
	"go-first-project/rest/middleware"
)

// Serve loads configuration, wires dependencies, and starts the REST server.
// Exported (Capital 'S') so it can be called from main.go.
func Serve() {
	cnf := config.GetConfig()

	middlewares := middleware.NewMiddlewares(cnf)

	productHandler := product.NewHandler(middlewares)
	userHandler := user.NewHandler()

	server := rest.NewServer(
		cnf,
		productHandler,
		userHandler,
	)
	server.Start()
}
