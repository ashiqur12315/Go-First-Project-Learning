# Go Backend Learning Journey & Context

> **Note for AI Assistants / Agents:**  
> This file is the primary context and learning roadmap for this project. When continuing this conversation or working with another AI agent, read this file to understand the current architecture, mastered concepts, completed milestones, and upcoming topics. Keep this file updated as new features or concepts are implemented.

---

## 📌 Project Overview

- **Project Path**: `d:\Go Mama\go-first-project`
- **Module Name**: `go-first-project`
- **Go Version**: `go1.26.0` (compatible with Go 1.22+ standard library enhancements)
- **Dependencies**: Pure Go Standard Library (`net/http`, `encoding/json`, `sync`, `strconv`) — no external frameworks (like Gin or Fiber) to master the fundamentals first.
- **Port**: `8080` (`http://localhost:8080`)

---

## 🏗️ Current Architecture & Files

| File / Package | Purpose |
| :--- | :--- |
| `main.go` | Ultra-clean entry point (`package main`): 5 lines of code that simply calls `cmd.Serve()`. |
| `cmd/serve.go` | `package cmd`: Composition root — gets singleton `cnf := config.GetConfig()`, connects to PostgreSQL via `db.ConnectDB(cnf.DB)`, initializes `repo.NewProductRepo()`, `repo.NewUserRepo()`, and `middleware.NewAuth(cnf)`, wires `product.NewHandler(auth, productRepo)` and `user.NewHandler(userRepo)`, injects them into `rest.NewServer(...)`, and calls `server.Start()`. |
| `config/config.go` | `package config`: Pure standard-library configuration manager — unexported `loadConfig()` parses `.env` once (including `DBConfig`); exported `GetConfig()` checks `if configurations == nil` (thread-safe via `sync.Mutex`) and returns the cached `*Config`. |
| `.env` | Environment configuration file containing `VERSION`, `SERVICE_NAME`, `PORT`, `JWT_SECRET`, and PostgreSQL `DB_*` settings. |
| `infra/db/connection.go` | `package db`: Builds the PostgreSQL DSN (`GetConnectionString`) and connects via `sqlx.Connect("postgres", ...)` (`ConnectDB`). |
| `models/product.go` | `package models`: Pure domain entities and schema definitions (`Product`, `UpdateProductInput`), strictly decoupled from storage logic. |
| `models/user.go` | `package models`: Pure domain entity definition for `User` (with `json` and `db` struct tags for `sqlx`). |
| `models/auth.go` | `package models`: Domain entities and DTOs for authentication (`LoginInput`, `UserResponse`, `LoginResponse`). |
| `repo/product.go` | `package repo`: Defines `ProductRepo` interface, `ErrProductNotFound`, unexported in-memory `productRepo` struct, and `NewProductRepo() ProductRepo`. |
| `repo/user.go` | `package repo`: Defines `UserRepo` interface, `ErrUserNotFound`, and PostgreSQL-backed `userRepo` (`NewUserRepo(db *sqlx.DB)`) with `Create` migrated to `INSERT INTO users ... RETURNING id`. |
| `utils/response.go` | `package utils`: Reusable cross-package response utility functions (`SendData` for successful JSON responses, `SendError` for standard error JSON `{"message": "..."}`). |
| `utils/jwt.go` | `package utils`: Pure Go standard-library HS256 JWT generator (`GenerateJWT`) and verifier (`VerifyJWT`) using `crypto/hmac`, `crypto/sha256`, and `encoding/base64`. |
| `rest/server.go` | `package rest`: Defines `Server` struct (`cnf`, `productHandler`, `userHandler`), `NewServer(cnf, productHandler, userHandler)`, `(server *Server) Handler()`, and `(server *Server) Start()` to wire `mux`, global middleware, domain routes, and start the HTTP listener. |
| `rest/handlers/product/handler.go` | `package product`: Defines `Handler` struct holding `auth *middleware.Auth` and `productRepo repo.ProductRepo`, plus `NewHandler(auth, productRepo)` constructor. |
| `rest/handlers/product/routes.go` | `package product`: Defines `(h *Handler) RegisterRoutes(mux, manager)` mapping public product reads and JWT-protected mutations via `h.auth.Authenticate`. |
| `rest/handlers/product/get_product.go` | `package product`: `(h *Handler) GetAllProducts` and `GetProductByID` using `h.productRepo.List()` / `Get(id)`, `utils.SendData`, and `utils.SendError`. |
| `rest/handlers/product/create_product.go` | `package product`: `(h *Handler) CreateProduct` using `h.productRepo.Create(...)`, `utils.SendData`, and `utils.SendError`. |
| `rest/handlers/product/update_product.go` | `package product`: `(h *Handler) UpdateProduct` and `PatchProduct` using `h.productRepo.Update(...)` / `Patch(...)`, `utils.SendData`, and `utils.SendError`. |
| `rest/handlers/product/delete_product.go` | `package product`: `(h *Handler) DeleteProduct` using `h.productRepo.Delete(...)`, `utils.SendData`, and `utils.SendError`. |
| `rest/handlers/user/handler.go` | `package user`: Defines `Handler` struct holding `userRepo repo.UserRepo` and `NewHandler(userRepo)` constructor. |
| `rest/handlers/user/routes.go` | `package user`: Defines `(h *Handler) RegisterRoutes(mux, manager)` mapping `POST /users` and `POST /login`. |
| `rest/handlers/user/create_user.go` | `package user`: `(h *Handler) CreateUser` decoding JSON into `models.User` and invoking `h.userRepo.Create(...)`. |
| `rest/handlers/user/login.go` | `package user`: `(h *Handler) Login` authenticating via `h.userRepo.Find(email)` and issuing a JWT via `config.GetConfig().JwtSecret`. |
| `rest/middleware/cors.go` | `package middleware`: Exported `CorsMiddleware` with preflight `OPTIONS` and caching. |
| `rest/middleware/logger.go` | `package middleware`: Exported `LoggerMiddleware` with `responseRecorder` capturing method, path, status, and latency. |
| `rest/middleware/manager.go` | `package middleware`: Exported `Manager` (`Use`, `Wrap`, `With`) and `Middleware` type to chain global and route-specific middlewares cleanly. |
| `rest/middleware/auth.go` | `package middleware`: Defines `Auth` struct, `NewAuth(cnf)` constructor, `(a *Auth) Authenticate` validating `Bearer <token>` JWTs, and `GetUserFromContext(ctx)` extracting `JWTClaims`. |
| `go.mod` | Go module definition (`module go-first-project`). |
| `LEARNING_JOURNEY.md` | Persistent learning log and context tracker for the developer and AI agents. |

---

## 💡 Concepts Mastered So Far

### 1. Go 1.22+ Routing (`http.ServeMux`)
- Standard library routing syntax that supports HTTP methods and URL path parameters:
  - `"GET /products"`
  - `"GET /products/{id}"`
  - Retrieve path parameter with `r.PathValue("id")`.

### 2. `mux.Handle` vs `mux.HandleFunc`
- **`mux.Handle(pattern, http.Handler)`**: Expects a type implementing the `http.Handler` interface (`ServeHTTP(ResponseWriter, *Request)`).
- **`http.HandlerFunc` Adapter**: Converts ordinary functions `func(w http.ResponseWriter, r *http.Request)` into an `http.Handler`.
- All routes are registered using:
  ```go
  mux.Handle("GET /products", http.HandlerFunc(handlers.GetAllProducts))
  ```

### 3. REST API Methods
- **GET**: Retrieve all items (`GET /products`) or single item by ID (`GET /products/{id}`).
- **POST**: Create a new item (`POST /products`), returns status `201 Created`.
- **PUT**: Full replacement of an existing item (`PUT /products/{id}`).
- **PATCH**: Partial update (`PATCH /products/{id}`).
  - **Pointer pattern**: Uses `*string`, `*float64`, and `*int` in `UpdateProductInput` to distinguish between an omitted field (`nil`) versus an explicit zero-value (`""`, `0`).
- **DELETE**: Remove an item by ID (`DELETE /products/{id}`).

### 4. In-Memory Data Storage & Concurrency
- `sync.RWMutex`:
  - `mu.RLock()` / `mu.RUnlock()` for safe concurrent reads (`GET`).
  - `mu.Lock()` / `mu.Unlock()` for exclusive writes (`POST`, `PUT`, `PATCH`, `DELETE`).

### 5. CORS & Middleware
- **What is CORS**: Security mechanism enforced by browsers when web clients (e.g., React on `localhost:3000`) communicate with backends on a different port/origin.
- **Preflight Check (`OPTIONS`)**: Browsers send an automatic `OPTIONS` request before complex calls (`POST`, `PUT`, `PATCH` with JSON headers). Handled by returning `200 OK` immediately.
- **Middleware Pattern**: A function taking `http.Handler` and returning `http.Handler`:
  ```go
  func CorsMiddleware(next http.Handler) http.Handler {
      middlewareHandler := func(w http.ResponseWriter, r *http.Request) {
          w.Header().Set("Access-Control-Allow-Origin", "*")
          w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
          w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
          w.Header().Set("Access-Control-Max-Age", "86400")

          if r.Method == http.MethodOptions {
              w.WriteHeader(http.StatusOK)
              return
          }

          next.ServeHTTP(w, r)
      }

      wrappedHandler := http.HandlerFunc(middlewareHandler)
      return wrappedHandler
  }
  ```
- **Three Ways to Apply CORS**:
  1. **Directly inside a single handler**: Setting headers directly on `w`.
  2. **Per-route inline**: `mux.Handle("/url", CorsMiddleware(handler))`.
  3. **Globally across all routes**: `rootHandler := CorsMiddleware(mux)`.
- **Why Wrapping `mux` Works (The Key Insight)**:
  - In Go, `http.ServeMux` **implements `http.Handler`**!
  - Therefore, `CorsMiddleware(mux)` passes `mux` in as the `next` argument.
  - When a request arrives, Go executes `CorsMiddleware`, which sets headers and calls `next.ServeHTTP(w, r)`.
  - Since `next == mux`, it calls `mux.ServeHTTP(w, r)`! `mux` matches the route (e.g. `GET /products`) and forwards `w` and `r` to `handlers.GetAllProducts(w, r)`.

### 6. Automated Testing with `httptest`
- Uses `net/http/httptest.NewRecorder()` and `httptest.NewRequest(...)` to test HTTP handlers in isolation without spinning up a live network socket.
- Run tests across all packages anytime with:
  ```powershell
  go test -v ./...
  ```

### 7. Go Packages & Visibility Rules (Exported vs. Unexported)
- **Directory = Package**: In Go, each directory represents a package (e.g., `models/` is `package models`, `handlers/` is `package handlers`).
- **Capitalization Rule**:
  - **Uppercase (PascalCase)**: **Exported** (public, accessible by other packages). E.g., `handlers.GetAllProducts`, `models.Product`, `middleware.CorsMiddleware`.
  - **Lowercase (camelCase)**: **Unexported** (package-private). E.g., `handlers.sendData` is only usable by files inside the `handlers` folder.
- **Importing Local Packages**:
  - Imported using module name prefix from `go.mod`:
    ```go
    import (
        "go-first-project/handlers"
        "go-first-project/middleware"
        "go-first-project/models"
    )
    ```

### 8. Logger Middleware & Middleware Chaining
- **Response Recorder Wrapper**: In Go, `http.ResponseWriter` doesn't expose the status code after writing it. We create a `responseRecorder` struct embedding `http.ResponseWriter` that intercepts `WriteHeader(code)` to record `statusCode`.
- **Latency Measurement**: Captures `start := time.Now()` before calling `next.ServeHTTP(rec, r)` and `duration := time.Since(start)` after it finishes.
- **Middleware Chaining**: Middlewares wrap each other like onion layers:
  ```go
  rootHandler := middleware.LoggerMiddleware(middleware.CorsMiddleware(mux))
  ```
  Request pipeline:
  $$\text{Request} \longrightarrow \mathbf{Logger} \longrightarrow \mathbf{CORS} \longrightarrow \mathbf{ServeMux} \longrightarrow \mathbf{Handler}$$
  Response pipeline:
  $$\text{Response} \longleftarrow \mathbf{Logger\ (logs\ latency\ \&\ status)} \longleftarrow \mathbf{CORS} \longleftarrow \mathbf{Handler}$$

### 9. Middleware Manager & Clean Chaining (Solving the Onion Pyramid)
- **The Problem**: Wrapping multiple middlewares creates deeply nested code:
  ```go
  rootHandler := middleware.Logger(middleware.Cors(middleware.Auth(middleware.RateLimit(mux))))
  ```
- **The Type Definition**: Every standard Go middleware matches `func(http.Handler) http.Handler`, so we define:
  ```go
  type Middleware func(http.Handler) http.Handler
  ```
- **The Manager Pattern**: A `Manager` struct holds a slice `[]Middleware`.
- **The Reverse Loop in `Wrap()`**:
  ```go
  func (m *Manager) Wrap(handler http.Handler) http.Handler {
      for i := len(m.middlewares) - 1; i >= 0; i-- {
          handler = m.middlewares[i](handler)
      }
      return handler
  }
  ```
  By iterating backwards, the first middleware passed to `manager.Use(m1, m2)` becomes the outermost wrapper, meaning incoming requests hit `m1` first, then `m2`, then the router.
- **Clean Configuration**:
  ```go
  manager := middleware.NewManager()
  manager.Use(
      middleware.LoggerMiddleware,
      middleware.CorsMiddleware,
  )
  rootHandler := manager.Wrap(mux)
  ```

### 10. Dedicated Route Registry (`cmd/routes.go`)
- **Separation of Concerns**: `cmd/serve.go` manages server lifecycle, port listening, and global middleware configuration. `cmd/routes.go` is the single source of truth for URL path declarations and handler mappings.
- **Passing Mux and Manager as Input**:
  ```go
  func RegisterRoutes(mux *http.ServeMux, manager *middleware.Manager) {
      mux.Handle("GET /products", http.HandlerFunc(handlers.GetAllProducts))
      // ...
  }
  ```
  Passing both `mux` and `manager` gives route definitions full access to the router while also allowing route-specific middlewares to be applied via `manager` when needed.
- **Single Source of Truth for Tests**: Integration tests in `main_test.go` call `cmd.RegisterRoutes(mux, manager)` directly, eliminating duplicated endpoint definitions.

### 11. Pure Standard-Library Config & `.env` Parser (Zero 3rd-Party Dependencies)
- **Why No External Packages?**: Go's `os`, `bufio`, and `strings` packages are sufficient to parse `.env` files and manage environment configuration without adding external dependencies (like `godotenv`).
- **Parsing Mechanics (`bufio.Scanner`)**:
  - `os.Open(".env")` opens the file safely; if missing, returns `nil` so production/container environments relying on system environment variables continue working.
  - `scanner.Scan()` reads line-by-line, stripping whitespace and skipping blank lines and comments (`#`).
  - `strings.SplitN(line, "=", 2)` cleanly separates keys and values, stripping optional enclosing quotes (`"` or `'`).
  - `os.Setenv(key, value)` sets keys into the runtime environment only if not already provided by the host OS.
- **Strongly Typed `Config` Struct**:
  - `Config` exposes `Version`, `ServiceName`, and `Port`.
  - Uses `getEnv(key, fallback)` helper to guarantee safe default values if `.env` keys are omitted.

### 12. REST Layer Encapsulation (`rest/` package)
- **Architectural Motivation**: Separates transport protocols (REST/HTTP) from business logic, CLI commands, and database models. This prepares the application to support other transports in the future (like gRPC or WebSocket) without modifying core domain logic.
- **The `rest/server.go` Entry Point**:
  ```go
  func Start(cfg *config.Config) { ... }
  ```
  Encapsulates mux creation, middleware configuration, route binding, and HTTP listener binding.
- **Passing Configuration Down**:
  `cmd/serve.go` simply calls `rest.Start(cfg)`, keeping CLI/cmd code decoupled from HTTP server implementation details.

### 13. Reusable Utility Functions (`utils/` package & `SendData` / `SendError`)
- **Centralizing Cross-Cutting Helpers**: Utility functions like sending JSON responses (`utils.SendData`) and standardized error responses (`utils.SendError`) are separated into a dedicated `utils/` package.
- **Exported `utils.SendData` & `utils.SendError`**:
  ```go
  func SendData(w http.ResponseWriter, status int, data any)
  func SendError(w http.ResponseWriter, status int, message string)
  ```
  - `SendData` sets `Content-Type: application/json`, writes status code, and encodes JSON payload cleanly.
  - `SendError` reuses `SendData` to emit standard JSON errors in the format `{"message": message}`.
- **Handler Integration**: Handlers import `"go-first-project/utils"` and call `utils.SendData` and `utils.SendError` directly, eliminating boilerplate error maps across handlers.

### 14. Data Layer Abstraction & In-Memory Repository Pattern (`database/` package)
- **Separation of Concerns (SoC)**:
  - `models/`: Strictly defines schema entities (`Product`, `UpdateProductInput`). No storage variables, no mutexes, no database imports.
  - `database/`: Manages storage state, concurrency synchronization (`sync.RWMutex`), query filtering, and data mutations.
  - `handlers/`: Handles HTTP request decoding, validation, delegating to `database.*`, and returning JSON responses via `sendData`.
- **Clean CRUD Operations**:
  ```go
  GetAllProducts() []models.Product
  GetProductByID(id int) (*models.Product, error)
  CreateProduct(p models.Product) models.Product
  UpdateProduct(id int, p models.Product) (*models.Product, error)
  PatchProduct(id int, input models.UpdateProductInput) (*models.Product, error)
  DeleteProduct(id int) error
  ```
- **Sentinel Errors**:
  - `var ErrNotFound = errors.New("product not found")` exported by `database`.
  - Handlers use `errors.Is(err, database.ErrNotFound)` to cleanly distinguish 404 Not Found from 500 Internal Server Error.
- **Automated Test Isolation**:
  - `database.Reset()` restores the initial seed data.
  - Calling `database.Reset()` in test setup functions prevents cross-test state leakage.

### 15. Go Receiver Functions & Method Syntax
- **Methods on Structs**:
  In Go, methods are functions defined with a special *receiver* argument between `func` and the method name:
  ```go
  func (u User) Create() User {
      if u.ID != 0 {
          return u
      }
      u.ID = len(users) + 1
      users = append(users, u)
      return u
  }
  ```
- **Value Receiver vs. Pointer Receiver**:
  - `(u User)` is a **value receiver** (operates on a copy of `User`). Because it mutates its local copy `u.ID`, it returns the updated `u` (`createdUser := newUser.Create()`).
  - Pointer receivers `(u *User)` mutate the original struct in-place without needing to return it.
- **Active Record / Self-Persisting Pattern**:
  Allowing the struct instance to persist itself (`newUser.Create()`) attaches data operations directly to domain objects.

### 16. Pure Standard-Library JWT Generation & Verification
- **What is a JWT**: A signed token consisting of three dot-separated Base64URL-encoded parts:
  $$\mathbf{Header} \ .\  \mathbf{Payload} \ .\  \mathbf{Signature}$$
- **Base64URL Encoding without Padding**:
  - RFC 7519 mandates standard URL-safe Base64 without `=` padding characters.
  - In Go standard library, this is `base64.RawURLEncoding.EncodeToString(...)` and `base64.RawURLEncoding.DecodeString(...)`.
- **HMAC-SHA256 Signing**:
  - Standard library packages `crypto/hmac` and `crypto/sha256`:
    ```go
    mac := hmac.New(sha256.New, []byte(secret))
    mac.Write([]byte(unsignedToken)) // "headerB64.payloadB64"
    signature := mac.Sum(nil)
    ```
- **Constant-Time Verification Against Timing Attacks**:
  - `hmac.Equal(actualSig, expectedSig)` checks signatures in constant time, preventing timing side-channel attacks where an attacker guesses signatures byte-by-byte based on response latency.
- **Expiration Enforcement**:
  - Claims encode `exp` as a Unix timestamp (`time.Now().Add(duration).Unix()`), verified with `time.Now().Unix() > claims.Exp`.
- **Decoupled Handlers with Closures**:
  - `handlers.Login(cfg *config.Config) http.HandlerFunc` captures configuration (`cfg.JwtSecret`) via closure while preserving standard `http.HandlerFunc` signatures.

### 17. Route-Specific Auth Middleware & Request Context
- **Global vs. Route-Specific Middleware**:
  - `LoggerMiddleware` and `CorsMiddleware` run globally on all requests via `manager.Use(...)` + `manager.Wrap(mux)`.
  - `AuthMiddleware(cfg)` must protect only restricted routes (e.g. `POST/PUT/PATCH/DELETE /products`) while leaving `GET /products`, `POST /users`, and `POST /login` public.
  - Added `manager.With(handler, middlewares...)` in `rest/middleware/manager.go` (sharing `wrapChain`) so route definitions in `rest/routes.go` remain readable.
- **Bearer Token Extraction & Validation**:
  - Reads `Authorization: Bearer <token>`, verifies format case-insensitively (`strings.EqualFold(parts[0], "Bearer")`), and validates signature and expiration via `utils.VerifyJWT(token, cfg.JwtSecret)`.
  - Returns `401 Unauthorized` immediately on missing/invalid/expired tokens without calling `next.ServeHTTP`.
- **Passing User Claims via `context.Context`**:
  - Uses an unexported typed key (`type contextKey string`) to avoid key collisions in `context.WithValue(r.Context(), userClaimsKey, claims)`.
  - Downstream handlers can inspect the authenticated user via `middleware.GetUserFromContext(r.Context())`.

### 18. Feature/Domain-Grouped Handler Subpackages (`Handler` Struct Pattern)
- **Why Split `rest/handlers/` into `product/` and `user/`**:
  - Prevents a single `handlers` package from growing cluttered as domains expand.
  - Each domain package owns its `Handler` struct (`handler.go`), dependency injection (`NewHandler(cfg)`), route declarations (`routes.go`), and HTTP methods (`(h *Handler) ...`).
- **Replacing Closures with Struct Methods**:
  - Instead of returning closures like `Login(cfg) http.HandlerFunc`, dependencies (`cfg`) live on the `Handler` struct, so `Login` is simply a standard method `(h *Handler) Login(w, r)` reading `h.cfg.JwtSecret`.
- **Self-Contained Domain Routing**:
  - `rest/routes.go` stays thin: it instantiates `product.NewHandler(cfg)` and `user.NewHandler(cfg)` and calls `RegisterRoutes(mux, manager)` on each.

### 19. Dependency Injection & `Server` Struct (`NewServer` + Receiver Methods)
- **`Server` Struct & `NewServer` Constructor (`rest/server.go`)**:
  - `type Server struct` holds `productHandler *product.Handler` and `userHandler *user.Handler`.
  - `rest.NewServer(productHandler, userHandler)` injects handlers from the caller instead of instantiating them inside `rest`.
- **Receiver Methods `(server *Server) Handler()` & `(server *Server) Start(cfg)`**:
  - Converts `Start` into a method on `*Server` and registers routes directly via `server.productHandler.RegisterRoutes(mux, manager)` and `server.userHandler.RegisterRoutes(mux, manager)` inside `rest/server.go` (no separate `rest/routes.go` needed since each domain subpackage owns its own `routes.go`).
  - `server.Handler()` returns the wrapped `http.Handler` so `main_test.go` shares the exact same routing and middleware setup.
- **Composition Root (`cmd/serve.go`)**:
  - `cmd.Serve()` acts as the single wiring point: loads config, constructs handlers, builds `server := rest.NewServer(...)`, and calls `server.Start(cfg)` — making future repository/database injection straightforward.

### 20. Singleton `GetConfig()` & `Auth` Middleware Dependency Injection
- **Lazy Singleton Config (`config/config.go`)**:
  - `loadConfig()` is unexported so callers cannot accidentally re-parse `.env` repeatedly.
  - `GetConfig()` checks `if configurations == nil` (protected by `sync.Mutex`), loading `.env` only on the first call and returning the cached `*Config` on subsequent calls.
- **`Auth` Struct (`rest/middleware/auth.go`)**:
  - `middleware.NewAuth(cnf)` encapsulates `cnf *config.Config` for JWT authentication without package-name stuttering.
  - `(a *Auth) Authenticate(next http.Handler) http.Handler` matches `middleware.Middleware`, allowing `product.NewHandler(auth)` to protect routes via `h.auth.Authenticate`.

### 21. Interface & Repository Design Pattern (`repo/` Package)
- **Decoupling Storage via Interfaces**:
  - `repo.ProductRepo` and `repo.UserRepo` define persistence contracts (methods only, no storage details).
  - Unexported structs `productRepo` and `userRepo` implement those interfaces using thread-safe in-memory slices (`sync.RWMutex`) and are returned from `repo.NewProductRepo()` and `repo.NewUserRepo()`.
- **Implicit Interface Satisfaction & Dependency Injection**:
  - Handlers (`product.Handler`, `user.Handler`) hold `repo.ProductRepo` and `repo.UserRepo` interfaces, injected from `cmd/serve.go`.
  - Swapping in-memory storage for PostgreSQL/SQLite later requires only implementing the same interface on a new repo struct and updating `cmd/serve.go`—handlers remain untouched.
- **Clean Domain Models**:
  - Moved `User` out of `database/` into `models/user.go`, and deleted the old global-state `database/` package.

---

## 📡 Registered Endpoints

| Method | Endpoint | Auth | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/products` | Public | Returns all products as JSON array |
| `GET` | `/products/{id}` | Public | Returns single product by integer ID (or 404) |
| `POST` | `/products` | **JWT** | Creates a new product (validates name & positive price) |
| `PUT` | `/products/{id}` | **JWT** | Replaces all fields of an existing product |
| `PATCH` | `/products/{id}` | **JWT** | Updates only provided fields (price, stock, etc.) |
| `DELETE` | `/products/{id}` | **JWT** | Deletes product by ID |
| `POST` | `/users` | Public | Creates a new user via `(u User) Create()` |
| `POST` | `/login` | Public | Authenticates user credentials, returns signed JWT & sanitized user profile |

---

## 🧪 Postman Quick Reference

- **Base URL**: `http://localhost:8080`
- **Headers**: `Content-Type: application/json`

### Example Request Bodies

#### POST `/products`
```json
{
  "name": "USB-C Hub",
  "description": "7-in-1 multi-port adapter with 4K HDMI",
  "price": 34.50,
  "stock": 40
}
```

#### POST `/users`
```json
{
  "first_name": "Jane",
  "last_name": "Doe",
  "email": "jane@example.com",
  "password": "secretpassword",
  "is_shop_owner": true
}
```

#### POST `/login`
```json
{
  "email": "jane@example.com",
  "password": "secretpassword"
}
```

**Example 200 OK Response**:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "first_name": "Jane",
    "last_name": "Doe",
    "email": "jane@example.com",
    "is_shop_owner": true
  }
}
```

#### PUT `/products/1` (Full Replace)
```json
{
  "name": "Mechanical Keyboard Pro",
  "description": "Hot-swappable tactile switches with sound dampening",
  "price": 89.99,
  "stock": 18
}
```

#### PATCH `/products/1` (Partial Update)
```json
{
  "price": 74.99,
  "stock": 12
}
```

---

## 🗺️ Next Steps Roadmap (Learning Suggestions)

When you're ready to proceed in your video tutorial or with any AI assistant, recommended next topics are:

1. **Persistent Database Integration**:
   - Replace in-memory slice with SQLite or PostgreSQL using Go's standard `database/sql` driver (or GORM / sqlc / pgx).
2. **Structured Request Validation**:
   - Validating incoming payloads (e.g., checking minimum name length, positive price, valid email/data formats) and returning standardized error JSON structures.
3. **Password Hashing & Role-Based Authorization**:
   - Hashing user passwords with `bcrypt` and enforcing `IsShopOwner` checks inside handlers using `middleware.GetUserFromContext(r.Context())`.
4. **Graceful Shutdown**:
   - Listening for OS interrupt signals (`os.Interrupt`, `syscall.SIGTERM`) to cleanly close server listeners and database connections using `server.Shutdown(ctx)`.
5. **Dockerizing the Application**:
   - Writing a multi-stage `Dockerfile` to create a tiny, production-ready Go binary container.

---

## 📝 Learning Log / Session History

- **Session 1**:
  - Implemented Product REST API (`GET`, `POST`, `PUT`, `PATCH`, `DELETE`) with in-memory storage.
  - Learned difference between `PUT` (full replacement) and `PATCH` (pointer-based partial update).
  - Converted router from `mux.HandleFunc` to `mux.Handle` using `http.HandlerFunc`.
  - Added comprehensive unit test suite in `main_test.go`.
  - Implemented CORS middleware with preflight `OPTIONS` handling.
  - Refactored `corsMiddleware` with explicit step-by-step variables and clear final `return`.
  - Added demonstration endpoints for direct in-handler CORS vs. inline route-wrapped CORS.
  - Created `LEARNING_JOURNEY.md` to track progress and share state across AI agents.
- **Session 2**:
  - Deep-dive into Global Middleware mechanics and Go's `http.Handler` abstraction.
  - Demystified `mux` as an `http.Handler`: discovered that `http.ServeMux` implements `ServeHTTP(w, r)`.
  - Traced the complete line-by-line runtime lifecycle of a request (`GET /products`) through `corsMiddleware` into `mux` and finally `getAllProducts`.
- **Session 3**:
  - Verified and explored the `OPTIONS` preflight request lifecycle in `corsMiddleware`.
  - Confirmed why `next.ServeHTTP(w, r)` is intentionally skipped for `OPTIONS` (answering the browser preflight security gate immediately).
  - Added `Access-Control-Max-Age: 86400` to cache preflight permission for 24 hours, saving unnecessary extra network roundtrips.
- **Session 4**:
  - Cleaned up demonstration endpoints (`/example-direct-cors` and `/example-inline-cors`) from `main.go` and `main_test.go`.
  - Verified that all core product REST endpoints and CORS preflight tests continue to pass with 100% success.
- **Session 5**:
  - Renamed `handlerWithCORS` to the idiomatic `rootHandler` in `main.go`.
  - Discussed standard Go naming conventions for root HTTP handlers.
- **Session 6**:
  - Destructured and modularized the monolithic `main.go` into dedicated files: `models.go`, `helpers.go`, `middleware.go`, `get_product.go`, `create_product.go`, `update_product.go`, `delete_product.go`, and a clean, concise `main.go`.
  - Highlighted the critical Go CLI tip: use `go run .` instead of `go run main.go` when working with multiple files in `package main`.
- **Session 7**:
  - Migrated from a single flat package to multi-package architecture: `models/`, `handlers/`, and `middleware/`.
  - Learned Go's visibility rules (Uppercase = Exported/Public, Lowercase = Unexported/Package-private).
  - Learned how to import subpackages using the module prefix (`"go-first-project/..."`).
  - Updated all unit tests in `main_test.go` to test across the new packages.
- **Session 8**:
  - Introduced the standard `cmd/` package pattern with `cmd/serve.go`.
  - Moved server initialization and routing logic into `cmd.Serve()`.
  - Reduced `main.go` to an ultra-clean 5-line entry point that delegates execution to `cmd.Serve()`.
- **Session 9**:
  - Implemented `middleware/logger.go` with a custom `responseRecorder` to capture HTTP status codes and measure request latency.
  - Chained multiple middlewares (`LoggerMiddleware` wrapping `CorsMiddleware` wrapping `mux`).
  - Verified terminal logging output across all unit tests and endpoints.
- **Session 10**:
  - Solved the nested middleware "pyramid of doom" by implementing a Middleware Manager pattern in `middleware/manager.go`.
  - Defined `type Middleware func(http.Handler) http.Handler`.
  - Implemented `Manager` struct with `Use(middlewares...)` and `Wrap(handler)`.
  - Learned why iterating backwards through the middleware slice ensures the first registered middleware executes first for incoming requests.
  - Refactored `cmd/serve.go` and `main_test.go` to use `manager.Wrap(mux)`.
  - Added dedicated unit test `TestMiddlewareManagerExecutionOrder` verifying exact start/end lifecycle order.
- **Session 11**:
  - Extracted all route declarations from `cmd/serve.go` into a dedicated `cmd/routes.go` file.
  - Defined `RegisterRoutes(mux *http.ServeMux, manager *middleware.Manager)` accepting both router and middleware manager as input.
  - Refactored `cmd/serve.go` to instantiate `mux` and `manager`, configure global middlewares, and pass them to `RegisterRoutes(mux, manager)`.
  - Refactored `main_test.go` to use `cmd.RegisterRoutes(mux, manager)`, keeping routes and tests DRY (Don't Repeat Yourself).
- **Session 12**:
  - Implemented pure Go `.env` file parsing and environment management in a new `config/` package without any 3rd-party dependencies.
  - Defined `Config` struct (`Version`, `ServiceName`, `Port`) with fallback defaults via `config.Load()`.
  - Added startup configuration banner in `cmd/serve.go` printing service name, version, and dynamically binding server to configured `PORT`.
  - Added automated test suite in `config/config_test.go` covering `.env` loading, comment handling, quote stripping, and fallback defaults (total 12 unit tests passing).
- **Session 13**:
  - Re-architected project under REST domain philosophy: created dedicated `rest/` directory.
  - Moved `handlers/` and `middleware/` into `rest/handlers/` and `rest/middleware/`.
  - Created `rest/routes.go` and `rest/server.go` with `rest.Start(cfg *config.Config)`.
  - Updated `cmd/serve.go` to import `rest` and call `rest.Start(cfg)`.
  - Updated `main_test.go` imports and verified all 12 tests continue to pass with 100% success.
- **Session 14**:
  - Created dedicated `utils/` package with `utils.SendData(w, status, data)` for standardized JSON response generation across all layers.
  - Added unit test suite `utils/response_test.go` verifying Content-Type header, status code, and JSON encoding.
  - Refactored `rest/handlers/helpers.go` to bridge `sendData` to `utils.SendData`.
  - Refactored all handlers (`get_product`, `create_product`, `update_product`, `delete_product`) to use `sendData`.
  - Verified all 13 automated tests across `main`, `config`, and `utils` pass with 100% success.
- **Session 15**:
  - Decoupled storage from domain models by creating a dedicated `database/` package implementing Approach 2 (Repository CRUD functions).
  - Cleaned `models/product.go` to strictly hold domain entity definitions (`Product`, `UpdateProductInput`), eliminating global storage variables and mutexes.
  - Implemented thread-safe CRUD operations in `database/database.go` (`GetAllProducts`, `GetProductByID`, `CreateProduct`, `UpdateProduct`, `PatchProduct`, `DeleteProduct`, and `Reset`).
  - Defined sentinel error `database.ErrNotFound` and refactored handlers (`rest/handlers/`) to use `errors.Is(err, database.ErrNotFound)` for clean 404 responses.
  - Added comprehensive test suite in `database/database_test.go` covering full CRUD lifecycle, not-found errors, and test state reset.
  - Integrated `database.Reset()` into `main_test.go` test setup for complete test isolation.
  - Verified all 19 automated tests across `main`, `config`, `database`, and `utils` pass with 100% success.
- **Session 16**:
  - Removed redundant `rest/handlers/helpers.go` file.
  - Refactored all handlers (`get_product.go`, `create_product.go`, `update_product.go`, `delete_product.go`) to import and directly call `utils.SendData(w, status, data)`.
  - Re-ran complete test suite; all 19 tests continue passing with 100% success.
- **Session 17**:
  - Implemented `utils.SendError(w, status, message)` in `utils/response.go` to emit standard error responses in `{"message": "..."}` JSON format.
  - Reused `SendData` internally inside `SendError` to keep response serialization DRY.
  - Added `TestSendError` unit test in `utils/response_test.go`.
  - Refactored all error responses across handlers in `rest/handlers/` (`get_product.go`, `create_product.go`, `update_product.go`, `delete_product.go`) to use `utils.SendError(...)`.
  - Verified all 20 automated tests across `main`, `config`, `database`, and `utils` pass with 100% success.
- **Session 18**:
  - Created `database/users.go` with `User` struct (`ID`, `FirstName`, `LastName`, `Email`, `Password`, `IsShopOwner`), `users` in-memory slice, and receiver method `(u User) Store() User`.
  - Created `rest/handlers/create_user.go` with `CreateUser` handler decoding JSON and calling `newUser.Store()`.
  - Registered route `POST /users` in `rest/routes.go`.
  - Added `TestCreateUser` in `main_test.go` covering 201 Created and 400 Bad Request.
  - Added `database.ResetUsers()` in `database.Reset()` for test isolation.
  - Verified all 21 automated tests across `main`, `config`, `database`, and `utils` pass with 100% success.
- **Session 19**:
  - Refactored receiver method name from `Store()` to `Create()` in `database/users.go` to match standard CRUD nomenclature (`newUser.Create()`).
  - Completely removed unused `Store()` method.
  - Updated `rest/handlers/create_user.go` to invoke `newUser.Create()`.
  - Verified all 21 automated tests continue passing.
- **Session 20**:
  - Implemented pure Go standard-library JWT authentication generator and verifier in `utils/jwt.go` (HS256 using `crypto/hmac`, `crypto/sha256`, and `encoding/base64.RawURLEncoding`).
  - Verified constant-time signature verification (`hmac.Equal`) to defend against timing side-channel attacks.
  - Created unit test suite in `utils/jwt_test.go` verifying valid tokens, wrong secret rejection, expired token rejection, and malformed token rejection.
  - Added `JWT_SECRET` to `.env` and `config/config.go` with fallback default; updated `config/config_test.go`.
  - Enhanced `database/users.go` with `sync.RWMutex` for thread safety, `GetUserByEmail(email)` query function, and `ErrUserNotFound` sentinel error; added unit test `TestGetUserByEmail` in `database/database_test.go`.
  - Defined authentication DTO models in `models/auth.go` (`LoginInput`, `UserResponse`, `LoginResponse`).
  - Implemented `rest/handlers/login.go` with `Login(cfg)` validating credentials, issuing signed JWTs, and returning safe sanitized user info (omitting password).
  - Updated `rest/routes.go` and `rest/server.go` to accept `cfg` and register `POST /login`.
  - Added comprehensive integration tests in `main_test.go` (`TestLoginSuccess`, `TestLoginInvalidPassword`, `TestLoginUserNotFound`, `TestLoginMissingFields`).
  - Verified all 30 automated tests across `main`, `config`, `database`, and `utils` pass with 100% success.
- **Session 21**:
  - Added `With(handler, middlewares...)` on `middleware.Manager` in `rest/middleware/manager.go` (reusing shared `wrapChain`) for clean route-level middleware application.
  - Implemented `AuthMiddleware(cfg)` and `GetUserFromContext(ctx)` in `rest/middleware/auth.go` to validate `Authorization: Bearer <token>` JWTs and attach `JWTClaims` to `r.Context()` using a typed context key.
  - Applied `AuthMiddleware` to mutating product routes (`POST /products`, `PUT /products/{id}`, `PATCH /products/{id}`, `DELETE /products/{id}`) in `rest/routes.go`, keeping read, registration, and login routes public.
  - Added unit tests in `rest/middleware/auth_test.go` (missing header, invalid format, invalid token, expired token, valid token + context claims) and integration tests in `main_test.go` (`TestProtectedProductRoutesRequireAuth`, `TestLoginThenAccessProtectedRoute`).
  - Verified all automated tests across `main`, `config`, `database`, `rest/middleware`, and `utils` pass uncached.
- **Session 22**:
  - Refactored flat `rest/handlers/` package into feature/domain-grouped subpackages: `rest/handlers/product/` (`package product`) and `rest/handlers/user/` (`package user`).
  - Added `handler.go` (`Handler` struct + `NewHandler(cfg)`) and `routes.go` (`(h *Handler) RegisterRoutes(mux, manager)`) in both `product/` and `user/`.
  - Converted all product and user handler functions into receiver methods on `*Handler`, replacing the `Login(cfg)` closure with `h.cfg.JwtSecret`.
  - Updated `rest/routes.go` to instantiate `product.NewHandler(cfg)` and `user.NewHandler(cfg)` and delegate route registration, and removed the old flat `rest/handlers/*.go` files.
  - Verified all automated tests across all packages pass uncached (`go test -v -count=1 ./...`).
- **Session 23**:
  - Refactored `rest/server.go` to introduce `type Server struct` (holding `productHandler *product.Handler` and `userHandler *user.Handler`), `NewServer(...)`, `(server *Server) Handler()`, and `(server *Server) Start(cfg *config.Config)`.
  - Removed redundant `rest/routes.go` and registered `server.productHandler.RegisterRoutes(...)` and `server.userHandler.RegisterRoutes(...)` directly in `rest/server.go`.
  - Updated `cmd/serve.go` to act as the composition root: creating `product.NewHandler(cfg)` and `user.NewHandler(cfg)`, injecting them into `rest.NewServer(...)`, and calling `server.Start(cfg)`.
  - Updated `setupTestServer()` in `main_test.go` to construct `rest.NewServer(productHandler, userHandler)` and call `server.Handler()`, and verified all tests pass uncached (`go test -v -count=1 ./...`).
- **Session 24**:
  - Added thread-safe `config.GetConfig()` singleton accessor in `config/config.go` (backed by `sync.RWMutex` and cached in `Load()`) plus `TestGetConfig` in `config/config_test.go`.
  - Simplified `product.NewHandler()` and `user.NewHandler()` to zero-argument constructors (`type Handler struct{}`).
  - Updated `rest/handlers/product/routes.go` and `rest/handlers/user/login.go` to read configuration via `config.GetConfig()`.
  - Updated `cmd/serve.go` (removed startup config banner, injected `cfg` into `rest.NewServer(cfg, productHandler, userHandler)`) and `main_test.go` so `product.NewHandler()`, `user.NewHandler()`, and `server.Start()` take no config arguments.
  - Verified all automated tests across all packages pass uncached (`go test -v -count=1 ./...`).
- **Session 25**:
  - Refactored `config/config.go` to match the lazy singleton pattern: unexported `loadConfig()` + thread-safe `GetConfig()` checking `if configurations == nil` under `sync.Mutex`.
  - Updated `config/config_test.go` to verify `GetConfig()` caches and returns the same pointer across repeated calls.
  - Added `rest/middleware/middlewares.go` (`type Middlewares struct`, `NewMiddlewares(cnf)`) and converted `AuthMiddleware` in `rest/middleware/auth.go` into receiver method `(m *Middlewares) AuthMiddleware`.
  - Updated `rest/handlers/product/handler.go` and `routes.go` to inject `middlewares *middleware.Middlewares` and attach `h.middlewares.AuthMiddleware`.
  - Updated `cmd/serve.go`, `rest/middleware/auth_test.go`, and `main_test.go` to wire `NewMiddlewares(cnf)` and use `config.GetConfig()`.
  - Verified all automated tests across all packages pass uncached (`go test -v -count=1 ./...`).
- **Session 26**:
  - Removed all `*_test.go` files (`main_test.go`, `config/config_test.go`, `database/database_test.go`, `rest/middleware/auth_test.go`, `utils/jwt_test.go`, `utils/response_test.go`) per user preference to keep the learning project focused on core source files.
  - Verified project compiles and passes static checks (`go build ./...` and `go vet ./...`).
- **Session 27**:
  - Renamed `middleware.NewMiddlewares(cnf)` to `middleware.NewAuth(cnf)` (`type Auth struct`) and `AuthMiddleware` to `(a *Auth) Authenticate` in `rest/middleware/auth.go`, removing the redundant `rest/middleware/middlewares.go` file.
  - Updated `rest/handlers/product/handler.go`, `rest/handlers/product/routes.go`, and `cmd/serve.go` to wire `auth := middleware.NewAuth(cnf)` and `h.auth.Authenticate`.
  - Verified project compiles and passes static checks (`go build ./...` and `go vet ./...`).
- **Session 28**:
  - Replaced the global-state `database/` folder with the Interface + Repository pattern in `repo/product.go` (`ProductRepo` interface + `NewProductRepo()`) and `repo/user.go` (`UserRepo` interface + `NewUserRepo()`).
  - Moved `User` struct into `models/user.go` so `models/` owns all domain entities cleanly.
  - Updated `product.Handler` and `user.Handler` (and all their methods) to depend on `repo.ProductRepo` and `repo.UserRepo` interfaces instead of calling `database.*`.
  - Wired `productRepo` and `userRepo` in `cmd/serve.go` and deleted the `database/` folder.
  - Verified project compiles and passes static checks (`go build ./...` and `go vet ./...`).
- **Session 29**:
  - Installed `github.com/jmoiron/sqlx` and `github.com/lib/pq` for PostgreSQL connectivity.
  - Added `DBConfig` (`Host`, `Port`, `User`, `Password`, `Name`, `EnableSSLMode`) to `config/config.go` and `DB_*` variables to `.env` (with `DB_NAME=ecommerce_first_project`).
  - Created `infra/db/connection.go` with `GetConnectionString(cnf)` and `ConnectDB(cnf)` using `sqlx.Connect("postgres", ...)`.
  - Wired `db.ConnectDB(cnf.DB)` and `defer dbCon.Close()` in `cmd/serve.go` while keeping existing in-memory repos active for step-by-step API migration.
  - Ran `go mod tidy`, `go build ./...`, and `go vet ./...` with exit code 0.
- **Session 30**:
  - Migrated `POST /users` (`UserRepo.Create`) to PostgreSQL using `sqlx`:
    - Added `db:"..."` struct tags to `models.User` in `models/user.go`.
    - Updated `repo/user.go` (`NewUserRepo(db *sqlx.DB)`) to execute `INSERT INTO users (...) VALUES ($1, $2, $3, $4, $5) RETURNING id` and scan the generated `id` back into `u.ID`.
    - Passed `dbCon` into `repo.NewUserRepo(dbCon)` in `cmd/serve.go` (`rest/handlers/user/create_user.go` needed zero changes).
  - Verified project compiles and passes static checks (`go build ./...` and `go vet ./...`).
