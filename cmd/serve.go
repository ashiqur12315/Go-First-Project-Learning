package cmd

import (
	"go-first-project/config"
	"go-first-project/rest"
	"go-first-project/rest/handlers/product"
	"go-first-project/rest/handlers/user"
)

// Serve loads configuration, wires dependencies, and starts the REST server.
// Exported (Capital 'S') so it can be called from main.go.
func Serve() {
	cfg := config.GetConfig()

	productHandler := product.NewHandler()
	userHandler := user.NewHandler()

	server := rest.NewServer(cfg, productHandler, userHandler)
	server.Start()
}
