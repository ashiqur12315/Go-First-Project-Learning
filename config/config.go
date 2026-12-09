package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"sync"
)

// DBConfig holds PostgreSQL database connection settings.
type DBConfig struct {
	Host          string
	Port          string
	User          string
	Password      string
	Name          string
	EnableSSLMode bool
}

// Config holds all application configuration values.
type Config struct {
	Version     string
	ServiceName string
	Port        string
	JwtSecret   string
	DB          *DBConfig
}

var (
	cfgMu          sync.Mutex
	configurations *Config
)

// LoadEnv reads a .env file and sets each key-value pair into the environment using os.Setenv.
// It silently skips if the file does not exist (useful for production or Docker environments).
func LoadEnv(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // No .env file found; proceed with system environment variables
		}
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comment lines starting with '#'
		if len(line) == 0 || strings.HasPrefix(line, "#") {
			continue
		}

		// Split on the first '=' character
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])

			// Strip optional wrapping quotes (e.g. "value" or 'value')
			value = strings.Trim(value, `"'`)

			// Only set into environment if not already set by the operating system
			if os.Getenv(key) == "" {
				os.Setenv(key, value)
			}
		}
	}

	return scanner.Err()
}

// getEnv retrieves an environment variable or returns a fallback default if not set.
func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

// loadConfig reads .env and populates the singleton configurations struct.
func loadConfig() {
	_ = LoadEnv(".env")

	enableSSL, err := strconv.ParseBool(getEnv("DB_ENABLE_SSL_MODE", "false"))
	if err != nil {
		enableSSL = false
	}

	dbConfig := &DBConfig{
		Host:          getEnv("DB_HOST", "localhost"),
		Port:          getEnv("DB_PORT", "5432"),
		User:          getEnv("DB_USER", "postgres"),
		Password:      getEnv("DB_PASSWORD", "postgres"),
		Name:          getEnv("DB_NAME", "ecommerce_first_project"),
		EnableSSLMode: enableSSL,
	}

	configurations = &Config{
		Version:     getEnv("VERSION", "1.0.0"),
		ServiceName: getEnv("SERVICE_NAME", "product-service"),
		Port:        getEnv("PORT", "8080"),
		JwtSecret:   getEnv("JWT_SECRET", "super-secret-jwt-key-for-learning"),
		DB:          dbConfig,
	}
}

// GetConfig returns the singleton Config, loading it only on the first call.
func GetConfig() *Config {
	cfgMu.Lock()
	defer cfgMu.Unlock()

	if configurations == nil {
		// first time
		loadConfig()
	}

	return configurations
}
