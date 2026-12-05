package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"go-first-project/config"
	"go-first-project/utils"
)

type contextKey string

const userClaimsKey contextKey = "user_claims"

// Auth holds configuration needed for JWT authentication middleware.
type Auth struct {
	cnf *config.Config
}

// NewAuth constructs an Auth middleware instance with the given configuration.
func NewAuth(cnf *config.Config) *Auth {
	return &Auth{
		cnf: cnf,
	}
}

// Authenticate verifies the Bearer JWT token in the Authorization header.
// On success, it attaches the decoded JWTClaims to the request context and
// forwards the request to the next handler.
func (a *Auth) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			utils.SendError(w, http.StatusUnauthorized, "Authorization header is required")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			utils.SendError(w, http.StatusUnauthorized, "Invalid authorization header format")
			return
		}

		tokenString := strings.TrimSpace(parts[1])
		claims, err := utils.VerifyJWT(tokenString, a.cnf.JwtSecret)
		if err != nil {
			if errors.Is(err, utils.ErrTokenExpired) {
				utils.SendError(w, http.StatusUnauthorized, "Token has expired")
				return
			}
			utils.SendError(w, http.StatusUnauthorized, "Invalid token")
			return
		}

		ctx := context.WithValue(r.Context(), userClaimsKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetUserFromContext extracts the authenticated user's JWTClaims from the request context.
func GetUserFromContext(ctx context.Context) (*utils.JWTClaims, bool) {
	claims, ok := ctx.Value(userClaimsKey).(*utils.JWTClaims)
	return claims, ok
}
