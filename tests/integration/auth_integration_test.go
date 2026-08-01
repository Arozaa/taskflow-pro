//go:build integration

// Integration tests run against a real PostgreSQL + Redis stack.
// They are excluded from normal `go test ./...` runs by the build tag.
// Run with: go test -tags=integration ./tests/integration/...
//
// These tests verify the full stack: HTTP → handler → service → repository → DB.
package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/Arozaa/taskflow-pro/internal/config"
	"github.com/Arozaa/taskflow-pro/internal/database"
	"github.com/Arozaa/taskflow-pro/internal/handler"
	pkgcache "github.com/Arozaa/taskflow-pro/internal/pkg/cache"
	"github.com/Arozaa/taskflow-pro/internal/pkg/token"
	"github.com/Arozaa/taskflow-pro/internal/pkg/validator"
	"github.com/Arozaa/taskflow-pro/internal/repository/cache"
	pgRepo "github.com/Arozaa/taskflow-pro/internal/repository/postgres"
	"github.com/Arozaa/taskflow-pro/internal/router"
	"github.com/Arozaa/taskflow-pro/internal/service"
)

// testServer holds a fully wired httptest.Server for integration testing.
type testServer struct {
	server *httptest.Server
	client *http.Client
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()

	// Load config from environment (set by CI or local .env.test)
	cfg := &config.Config{}
	cfg.App.Env = "test"
	cfg.Database.Host = getEnv("DB_HOST", "localhost")
	cfg.Database.Port = getEnv("DB_PORT", "5432")
	cfg.Database.User = getEnv("DB_USER", "postgres")
	cfg.Database.Password = getEnv("DB_PASSWORD", "postgres")
	cfg.Database.Name = getEnv("DB_NAME", "taskflow_test")
	cfg.Database.SSLMode = "disable"
	cfg.Database.MaxOpenConns = 5
	cfg.Database.MaxIdleConns = 5
	cfg.Database.ConnMaxLifetime = time.Minute
	cfg.Redis.Host = getEnv("REDIS_HOST", "localhost")
	cfg.Redis.Port = getEnv("REDIS_PORT", "6379")
	cfg.JWT.Secret = getEnv("JWT_SECRET", "test-secret-key-at-least-32-bytes-long")
	cfg.JWT.AccessTokenTTL = 15 * time.Minute
	cfg.JWT.RefreshTokenTTL = 168 * time.Hour
	cfg.Rate.Requests = 10000 // high limit so tests don't get rate-limited
	cfg.Rate.Window = time.Minute
	cfg.CORS.AllowedOrigins = "*"
	cfg.Log.Level = "error" // suppress logs during tests
	cfg.Log.Format = "json"

	db, err := database.NewPostgres(cfg.Database, cfg.App.Env)
	if err != nil {
		t.Fatalf("failed to connect to test DB: %v", err)
	}

	redisClient, err := database.NewRedis(cfg.Redis)
	if err != nil {
		t.Fatalf("failed to connect to test Redis: %v", err)
	}

	redisCache := cache.New(redisClient)
	var appCache pkgcache.Cache = redisCache
	tokenMgr := token.NewManager(cfg.JWT.Secret, cfg.JWT.AccessTokenTTL, cfg.JWT.RefreshTokenTTL)
	validate := validator.New()

	userRepo := pgRepo.NewUserRepo(db)
	tokenRepo := pgRepo.NewRefreshTokenRepo(db)
	wsRepo := pgRepo.NewWorkspaceRepo(db)
	projectRepo := pgRepo.NewProjectRepo(db)
	taskRepo := pgRepo.NewTaskRepo(db)
	activityRepo := pgRepo.NewActivityRepo(db)
	notifRepo := pgRepo.NewNotificationRepo(db)

	authSvc := service.NewAuthService(userRepo, tokenRepo, tokenMgr, appCache)
	wsSvc := service.NewWorkspaceService(wsRepo, userRepo, appCache)
	projectSvc := service.NewProjectService(projectRepo, wsRepo, activityRepo)
	taskSvc := service.NewTaskService(taskRepo, projectRepo, wsRepo, activityRepo, notifRepo)

	healthHandler := handler.NewHealthHandler(db, redisClient)
	authHandler := handler.NewAuthHandler(authSvc, validate, cfg.JWT.AccessTokenTTL)
	wsHandler := handler.NewWorkspaceHandler(wsSvc, validate)
	projectHandler := handler.NewProjectHandler(projectSvc, validate)
	taskHandler := handler.NewTaskHandler(taskSvc, validate)

	deps := router.Deps{
		Health:    healthHandler,
		Auth:      authHandler,
		Workspace: wsHandler,
		Project:   projectHandler,
		Task:      taskHandler,
	}

	h := router.New(cfg, deps, tokenMgr, appCache)
	srv := httptest.NewServer(h)

	t.Cleanup(func() {
		srv.Close()
		// Clean up test data (truncate tables)
		db.Exec("TRUNCATE users, refresh_tokens, workspaces, workspace_members CASCADE")
		redisClient.FlushDB(t.Context())
	})

	return &testServer{
		server: srv,
		client: srv.Client(),
	}
}

func (ts *testServer) do(method, path string, body any, token string) *http.Response {
	var buf *bytes.Buffer
	if body != nil {
		data, _ := json.Marshal(body)
		buf = bytes.NewBuffer(data)
	} else {
		buf = &bytes.Buffer{}
	}

	req, _ := http.NewRequest(method, ts.server.URL+path, buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, _ := ts.client.Do(req)
	return resp
}

func (ts *testServer) decode(resp *http.Response, dst any) {
	defer resp.Body.Close()
	_ = json.NewDecoder(resp.Body).Decode(dst)
}

// ---- Tests ----

func TestIntegration_RegisterAndLogin(t *testing.T) {
	srv := newTestServer(t)

	// Use a unique email per test run to avoid conflicts
	email := fmt.Sprintf("alice-%d@example.com", time.Now().UnixNano())

	// 1. Register
	regResp := srv.do("POST", "/api/v1/auth/register", map[string]string{
		"email":     email,
		"username":  fmt.Sprintf("alice%d", time.Now().UnixNano()%100000),
		"password":  "securepassword123",
		"full_name": "Alice Smith",
	}, "")

	if regResp.StatusCode != http.StatusCreated {
		t.Fatalf("register: expected 201, got %d", regResp.StatusCode)
	}

	var authResp map[string]any
	srv.decode(regResp, &authResp)

	accessToken, ok := authResp["access_token"].(string)
	if !ok || accessToken == "" {
		t.Fatal("register: expected access_token in response")
	}

	// 2. Login with same credentials
	loginResp := srv.do("POST", "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": "securepassword123",
	}, "")

	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("login: expected 200, got %d", loginResp.StatusCode)
	}

	// 3. Access protected route with token
	meResp := srv.do("GET", "/api/v1/auth/me", nil, accessToken)
	if meResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /me: expected 200, got %d", meResp.StatusCode)
	}

	var me map[string]any
	srv.decode(meResp, &me)
	if me["email"] != email {
		t.Errorf("expected email %q in /me response, got %v", email, me["email"])
	}
}

func TestIntegration_LoginWrongPassword(t *testing.T) {
	srv := newTestServer(t)
	email := fmt.Sprintf("bob-%d@example.com", time.Now().UnixNano())

	// Register first
	srv.do("POST", "/api/v1/auth/register", map[string]string{
		"email":     email,
		"username":  fmt.Sprintf("bob%d", time.Now().UnixNano()%100000),
		"password":  "correctpassword",
		"full_name": "Bob",
	}, "")

	// Login with wrong password
	resp := srv.do("POST", "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": "wrongpassword",
	}, "")

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestIntegration_ProtectedRouteWithoutToken(t *testing.T) {
	srv := newTestServer(t)

	resp := srv.do("GET", "/api/v1/auth/me", nil, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401 for missing token, got %d", resp.StatusCode)
	}
}

func TestIntegration_HealthEndpoints(t *testing.T) {
	srv := newTestServer(t)

	for _, path := range []string{"/health", "/readyz"} {
		resp := srv.do("GET", path, nil, "")
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s: expected 200, got %d", path, resp.StatusCode)
		}
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
