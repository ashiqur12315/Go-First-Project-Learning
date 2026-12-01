package middleware

import "go-first-project/config"

// Middlewares holds shared dependencies (such as configuration) for HTTP middlewares.
type Middlewares struct {
	cnf *config.Config
}

// NewMiddlewares constructs a Middlewares instance with the given configuration.
func NewMiddlewares(cnf *config.Config) *Middlewares {
	return &Middlewares{
		cnf: cnf,
	}
}
