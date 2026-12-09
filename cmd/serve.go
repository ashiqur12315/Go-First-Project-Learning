package cmd

import (
	"fmt"
	"os"

	"go-first-project/config"
	"go-first-project/infra/db"
	"go-first-project/repo"
	"go-first-project/rest"
	"go-first-project/rest/handlers/product"
	"go-first-project/rest/handlers/user"
	"go-first-project/rest/middleware"
)

// Serve loads configuration, connects to PostgreSQL, wires dependencies, and starts the REST server.
// Exported (Capital 'S') so it can be called from main.go.
func Serve() {
	cnf := config.GetConfig()

	dbCon, err := db.ConnectDB(cnf.DB)
	if err != nil {
		fmt.Println("Failed to connect to PostgreSQL:", err)
		os.Exit(1)
	}
	defer dbCon.Close()
	fmt.Println("Connected to PostgreSQL successfully")

	productRepo := repo.NewProductRepo()
	userRepo := repo.NewUserRepo(dbCon)

	auth := middleware.NewAuth(cnf)

	productHandler := product.NewHandler(auth, productRepo)
	userHandler := user.NewHandler(userRepo)

	server := rest.NewServer(
		cnf,
		productHandler,
		userHandler,
	)
	server.Start()
}
