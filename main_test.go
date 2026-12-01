package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-first-project/config"
	"go-first-project/database"
	"go-first-project/models"
	"go-first-project/rest"
	"go-first-project/rest/handlers/product"
	"go-first-project/rest/handlers/user"
	"go-first-project/rest/middleware"
	"go-first-project/utils"
)

func setupTestServer() http.Handler {
	database.Reset()
	cfg := config.Load()

	productHandler := product.NewHandler()
	userHandler := user.NewHandler()

	server := rest.NewServer(cfg, productHandler, userHandler)
	return server.Handler()
}

func generateTestToken(t *testing.T) string {
	t.Helper()
	cfg := config.Load()
	token, err := utils.GenerateJWT(1, "test@example.com", true, cfg.JwtSecret, 1*time.Hour)
	if err != nil {
		t.Fatalf("failed to generate test token: %v", err)
	}
	return token
}

func TestGetAllProducts(t *testing.T) {
	server := setupTestServer()
	req := httptest.NewRequest("GET", "/products", nil)
	rr := httptest.NewRecorder()

	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var prods []models.Product
	if err := json.Unmarshal(rr.Body.Bytes(), &prods); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(prods) == 0 {
		t.Fatalf("expected products to be non-empty")
	}
}

func TestGetProductByID(t *testing.T) {
	server := setupTestServer()
	req := httptest.NewRequest("GET", "/products/1", nil)
	rr := httptest.NewRecorder()

	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var prod models.Product
	if err := json.Unmarshal(rr.Body.Bytes(), &prod); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if prod.ID != 1 {
		t.Fatalf("expected ID 1, got %d", prod.ID)
	}
}

func TestCreateProduct(t *testing.T) {
	server := setupTestServer()
	token := generateTestToken(t)
	body := `{"name": "Gaming Headset", "description": "7.1 surround sound", "price": 49.99, "stock": 20}`
	req := httptest.NewRequest("POST", "/products", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()

	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rr.Code)
	}

	var prod models.Product
	if err := json.Unmarshal(rr.Body.Bytes(), &prod); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if prod.Name != "Gaming Headset" || prod.ID == 0 {
		t.Fatalf("unexpected created product: %+v", prod)
	}
}

func TestUpdateProduct(t *testing.T) {
	server := setupTestServer()
	token := generateTestToken(t)
	body := `{"name": "Updated Keyboard", "description": "New description", "price": 99.99, "stock": 30}`
	req := httptest.NewRequest("PUT", "/products/1", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()

	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var prod models.Product
	if err := json.Unmarshal(rr.Body.Bytes(), &prod); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if prod.Name != "Updated Keyboard" || prod.Price != 99.99 {
		t.Fatalf("unexpected updated product: %+v", prod)
	}
}

func TestPatchProduct(t *testing.T) {
	server := setupTestServer()
	token := generateTestToken(t)
	// Only update price
	body := `{"price": 109.99}`
	req := httptest.NewRequest("PATCH", "/products/1", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()

	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var prod models.Product
	if err := json.Unmarshal(rr.Body.Bytes(), &prod); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if prod.Price != 109.99 || prod.Name != "Mechanical Keyboard" {
		t.Fatalf("unexpected patched product: %+v", prod)
	}
}

func TestDeleteProduct(t *testing.T) {
	server := setupTestServer()
	token := generateTestToken(t)
	req := httptest.NewRequest("DELETE", "/products/2", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()

	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	// Verify it cannot be fetched
	req2 := httptest.NewRequest("GET", "/products/2", nil)
	rr2 := httptest.NewRecorder()
	server.ServeHTTP(rr2, req2)

	if rr2.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rr2.Code)
	}
}

func TestCORSPreflightOptions(t *testing.T) {
	server := setupTestServer()
	req := httptest.NewRequest("OPTIONS", "/products", nil)
	rr := httptest.NewRecorder()

	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200 for OPTIONS preflight, got %d", rr.Code)
	}

	if origin := rr.Header().Get("Access-Control-Allow-Origin"); origin != "*" {
		t.Fatalf("expected Access-Control-Allow-Origin '*', got %q", origin)
	}

	if methods := rr.Header().Get("Access-Control-Allow-Methods"); methods == "" {
		t.Fatalf("expected Access-Control-Allow-Methods header to be set")
	}

	if headers := rr.Header().Get("Access-Control-Allow-Headers"); headers == "" {
		t.Fatalf("expected Access-Control-Allow-Headers header to be set")
	}
}

func TestCORSHeadersOnGet(t *testing.T) {
	server := setupTestServer()
	req := httptest.NewRequest("GET", "/products", nil)
	rr := httptest.NewRecorder()

	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	if origin := rr.Header().Get("Access-Control-Allow-Origin"); origin != "*" {
		t.Fatalf("expected Access-Control-Allow-Origin '*', got %q", origin)
	}
}

func TestMiddlewareManagerExecutionOrder(t *testing.T) {
	var executionOrder []string

	m1 := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			executionOrder = append(executionOrder, "m1_start")
			next.ServeHTTP(w, r)
			executionOrder = append(executionOrder, "m1_end")
		})
	}

	m2 := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			executionOrder = append(executionOrder, "m2_start")
			next.ServeHTTP(w, r)
			executionOrder = append(executionOrder, "m2_end")
		})
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		executionOrder = append(executionOrder, "handler")
		w.WriteHeader(http.StatusOK)
	})

	mgr := middleware.NewManager()
	mgr.Use(m1, m2)
	wrapped := mgr.Wrap(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()
	wrapped.ServeHTTP(rr, req)

	expectedOrder := []string{"m1_start", "m2_start", "handler", "m2_end", "m1_end"}
	if len(executionOrder) != len(expectedOrder) {
		t.Fatalf("expected %d events, got %d: %v", len(expectedOrder), len(executionOrder), executionOrder)
	}

	for i, v := range expectedOrder {
		if executionOrder[i] != v {
			t.Errorf("at index %d: expected %s, got %s", i, v, executionOrder[i])
		}
	}
}

func TestCreateUser(t *testing.T) {
	server := setupTestServer()
	body := `{"first_name": "John", "last_name": "Doe", "email": "john@example.com", "password": "secret", "is_shop_owner": true}`
	req := httptest.NewRequest("POST", "/users", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	server.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rr.Code)
	}

	var user database.User
	if err := json.Unmarshal(rr.Body.Bytes(), &user); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if user.ID != 1 || user.FirstName != "John" || user.LastName != "Doe" || !user.IsShopOwner {
		t.Fatalf("unexpected created user: %+v", user)
	}

	// Test invalid JSON payload
	reqInvalid := httptest.NewRequest("POST", "/users", bytes.NewBufferString(`{invalid json`))
	reqInvalid.Header.Set("Content-Type", "application/json")
	rrInvalid := httptest.NewRecorder()

	server.ServeHTTP(rrInvalid, reqInvalid)

	if rrInvalid.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 for invalid data, got %d", rrInvalid.Code)
	}
}

func TestLoginSuccess(t *testing.T) {
	server := setupTestServer()

	// 1. Create a user
	userBody := `{"first_name": "Alice", "last_name": "Smith", "email": "alice@example.com", "password": "mypassword123", "is_shop_owner": true}`
	createReq := httptest.NewRequest("POST", "/users", bytes.NewBufferString(userBody))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	server.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("failed to create user: status %d", createRec.Code)
	}

	// 2. Perform login
	loginBody := `{"email": "alice@example.com", "password": "mypassword123"}`
	loginReq := httptest.NewRequest("POST", "/login", bytes.NewBufferString(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	server.ServeHTTP(loginRec, loginReq)

	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", loginRec.Code, loginRec.Body.String())
	}

	var res models.LoginResponse
	if err := json.Unmarshal(loginRec.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to decode login response: %v", err)
	}

	if res.Token == "" {
		t.Fatal("expected non-empty JWT token")
	}

	if res.User.Email != "alice@example.com" || res.User.FirstName != "Alice" || !res.User.IsShopOwner {
		t.Fatalf("unexpected user response data: %+v", res.User)
	}

	// Verify token can be parsed and verified with our secret
	cfg := config.Load()
	claims, err := utils.VerifyJWT(res.Token, cfg.JwtSecret)
	if err != nil {
		t.Fatalf("failed to verify returned JWT token: %v", err)
	}

	if claims.Email != "alice@example.com" || !claims.IsShopOwner {
		t.Fatalf("claims mismatch in token: %+v", claims)
	}
}

func TestLoginInvalidPassword(t *testing.T) {
	server := setupTestServer()

	// Create user
	userBody := `{"first_name": "Bob", "last_name": "Jones", "email": "bob@example.com", "password": "correctpassword", "is_shop_owner": false}`
	createReq := httptest.NewRequest("POST", "/users", bytes.NewBufferString(userBody))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	server.ServeHTTP(createRec, createReq)

	// Attempt login with wrong password
	loginBody := `{"email": "bob@example.com", "password": "wrongpassword"}`
	loginReq := httptest.NewRequest("POST", "/login", bytes.NewBufferString(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	server.ServeHTTP(loginRec, loginReq)

	if loginRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401 for wrong password, got %d", loginRec.Code)
	}
}

func TestLoginUserNotFound(t *testing.T) {
	server := setupTestServer()

	loginBody := `{"email": "nonexistent@example.com", "password": "anypassword"}`
	loginReq := httptest.NewRequest("POST", "/login", bytes.NewBufferString(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	server.ServeHTTP(loginRec, loginReq)

	if loginRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401 for non-existent user, got %d", loginRec.Code)
	}
}

func TestLoginMissingFields(t *testing.T) {
	server := setupTestServer()

	// Missing password
	loginBody := `{"email": "test@example.com", "password": ""}`
	loginReq := httptest.NewRequest("POST", "/login", bytes.NewBufferString(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	server.ServeHTTP(loginRec, loginReq)

	if loginRec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 for missing password, got %d", loginRec.Code)
	}
}

func TestProtectedProductRoutesRequireAuth(t *testing.T) {
	server := setupTestServer()

	cases := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/products", `{"name":"Item","price":10}`},
		{http.MethodPut, "/products/1", `{"name":"Item","price":10}`},
		{http.MethodPatch, "/products/1", `{"price":10}`},
		{http.MethodDelete, "/products/1", ``},
	}

	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path+" without token", func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()
			server.ServeHTTP(rr, req)

			if rr.Code != http.StatusUnauthorized {
				t.Fatalf("expected status 401, got %d", rr.Code)
			}
		})
	}
}

func TestLoginThenAccessProtectedRoute(t *testing.T) {
	server := setupTestServer()

	// 1. Register user
	userBody := `{"first_name": "Shop", "last_name": "Owner", "email": "owner@example.com", "password": "secret", "is_shop_owner": true}`
	createUserReq := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(userBody))
	createUserReq.Header.Set("Content-Type", "application/json")
	createUserRec := httptest.NewRecorder()
	server.ServeHTTP(createUserRec, createUserReq)

	if createUserRec.Code != http.StatusCreated {
		t.Fatalf("failed to create user: status %d", createUserRec.Code)
	}

	// 2. Login to obtain JWT
	loginBody := `{"email": "owner@example.com", "password": "secret"}`
	loginReq := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	server.ServeHTTP(loginRec, loginReq)

	if loginRec.Code != http.StatusOK {
		t.Fatalf("failed to login: status %d", loginRec.Code)
	}

	var loginRes models.LoginResponse
	if err := json.Unmarshal(loginRec.Body.Bytes(), &loginRes); err != nil {
		t.Fatalf("failed to decode login response: %v", err)
	}

	// 3. Create product using Bearer token
	prodBody := `{"name": "Protected Item", "description": "Created with JWT", "price": 25.50, "stock": 10}`
	prodReq := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(prodBody))
	prodReq.Header.Set("Content-Type", "application/json")
	prodReq.Header.Set("Authorization", "Bearer "+loginRes.Token)
	prodRec := httptest.NewRecorder()
	server.ServeHTTP(prodRec, prodReq)

	if prodRec.Code != http.StatusCreated {
		t.Fatalf("expected status 201 with valid JWT, got %d: %s", prodRec.Code, prodRec.Body.String())
	}
}
