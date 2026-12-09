package db

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"go-first-project/config"
)

// GetConnectionString builds a PostgreSQL DSN string from DBConfig.
func GetConnectionString(cnf *config.DBConfig) string {
	sslMode := "disable"
	if cnf.EnableSSLMode {
		sslMode = "require"
	}

	return fmt.Sprintf(
		"user=%s password=%s host=%s port=%s dbname=%s sslmode=%s",
		cnf.User,
		cnf.Password,
		cnf.Host,
		cnf.Port,
		cnf.Name,
		sslMode,
	)
}

// ConnectDB opens a PostgreSQL connection pool via sqlx and verifies it with Ping.
func ConnectDB(cnf *config.DBConfig) (*sqlx.DB, error) {
	connStr := GetConnectionString(cnf)
	dbCon, err := sqlx.Connect("postgres", connStr)
	if err != nil {
		return nil, err
	}
	return dbCon, nil
}
