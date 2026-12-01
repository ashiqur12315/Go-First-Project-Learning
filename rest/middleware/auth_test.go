package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-first-project/config"
	"go-first-project/utils"
)

func TestAuthMiddleware(t *testing.T) {
	cfg := &config.Config{JwtSecret: "test-secret-key"}
	authMw := AuthMiddleware(cfg)

	protectedHandler := authMw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := GetUserFromContext(r.Context())
		if !ok || claims == nil {
			t.Fatal("expected user claims in context")
		}
		utils.SendData(w, http.StatusOK, claims)
	}))

	t.Run("missing authorization header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		rr := httptest.NewRecorder()
		protectedHandler.ServeHTTP(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("expected status 401, got %d", rr.Code)
		}
	})

	t.Run("invalid header format", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Token abc123")
		rr := httptest.NewRecorder()
		protectedHandler.ServeHTTP(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("expected status 401, got %d", rr.Code)
		}
	})

	t.Run("invalid token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer invalid.token.value")
		rr := httptest.NewRecorder()
		protectedHandler.ServeHTTP(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("expected status 401, got %d", rr.Code)
		}
	})

	t.Run("expired token", func(t *testing.T) {
		expiredToken, err := utils.GenerateJWT(7, "expired@example.com", false, cfg.JwtSecret, -1*time.Second)
		if err != nil {
			t.Fatalf("failed to generate expired token: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+expiredToken)
		rr := httptest.NewRecorder()
		protectedHandler.ServeHTTP(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("expected status 401, got %d", rr.Code)
		}
	})

	t.Run("valid token attaches claims to context", func(t *testing.T) {
		token, err := utils.GenerateJWT(99, "valid@example.com", true, cfg.JwtSecret, 1*time.Hour)
		if err != nil {
			t.Fatalf("failed to generate token: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rr := httptest.NewRecorder()
		protectedHandler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rr.Code)
		}

		var claims utils.JWTClaims
		if err := json.Unmarshal(rr.Body.Bytes(), &claims); err != nil {
			t.Fatalf("failed to decode claims: %v", err)
		}

		if claims.UserID != 99 || claims.Email != "valid@example.com" || !claims.IsShopOwner {
			t.Fatalf("unexpected claims in response: %+v", claims)
		}
	})
}
