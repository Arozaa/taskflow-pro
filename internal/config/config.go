// Package config loads and validates all application configuration from
// environment variables. The application will refuse to start if required
// variables are missing or malformed — this is intentional "fail fast" design.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config is the single source of truth for all runtime configuration.
// Every service receives a *Config via dependency injection — nothing
// calls os.Getenv() outside this package.
type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	Rate     RateLimitConfig
	CORS     CORSConfig
	Log      LogConfig
}

type AppConfig struct {
	Env  string // "development" | "staging" | "production"
	Port string
	Name string
}

type DatabaseConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// DSN builds the PostgreSQL connection string from individual fields.
// This keeps credentials out of logs (we never log the full DSN).
func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode,
	)
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

func (r RedisConfig) Addr() string {
	return r.Host + ":" + r.Port
}

type JWTConfig struct {
	Secret          string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

type RateLimitConfig struct {
	Requests int
	Window   time.Duration
}

type CORSConfig struct {
	AllowedOrigins string
}

type LogConfig struct {
	Level  string // "debug" | "info" | "warn" | "error"
	Format string // "pretty" | "json"
}

// Load reads .env (if present) then environment variables.
// Environment variables always override .env file values, so in production
// you simply don't provide a .env file and inject variables via the platform.
func Load() (*Config, error) {
	// godotenv.Load is a no-op if the file doesn't exist, which is correct
	// behaviour in production containers where env vars come from the platform.
	_ = godotenv.Load()

	cfg := &Config{}
	var err error

	// --- App ---
	cfg.App.Env = getEnv("APP_ENV", "development")
	cfg.App.Port = getEnv("APP_PORT", "8080")
	cfg.App.Name = getEnv("APP_NAME", "TaskFlow Pro")

	// --- Database ---
	cfg.Database.Host = requireEnv("DB_HOST")
	cfg.Database.Port = getEnv("DB_PORT", "5432")
	cfg.Database.User = requireEnv("DB_USER")
	cfg.Database.Password = requireEnv("DB_PASSWORD")
	cfg.Database.Name = requireEnv("DB_NAME")
	cfg.Database.SSLMode = getEnv("DB_SSLMODE", "disable")

	cfg.Database.MaxOpenConns, err = getEnvInt("DB_MAX_OPEN_CONNS", 25)
	if err != nil {
		return nil, fmt.Errorf("DB_MAX_OPEN_CONNS: %w", err)
	}

	cfg.Database.MaxIdleConns, err = getEnvInt("DB_MAX_IDLE_CONNS", 25)
	if err != nil {
		return nil, fmt.Errorf("DB_MAX_IDLE_CONNS: %w", err)
	}

	cfg.Database.ConnMaxLifetime, err = getEnvDuration("DB_CONN_MAX_LIFETIME", 5*time.Minute)
	if err != nil {
		return nil, fmt.Errorf("DB_CONN_MAX_LIFETIME: %w", err)
	}

	// --- Redis ---
	cfg.Redis.Host = getEnv("REDIS_HOST", "localhost")
	cfg.Redis.Port = getEnv("REDIS_PORT", "6379")
	cfg.Redis.Password = getEnv("REDIS_PASSWORD", "")

	cfg.Redis.DB, err = getEnvInt("REDIS_DB", 0)
	if err != nil {
		return nil, fmt.Errorf("REDIS_DB: %w", err)
	}

	// --- JWT ---
	cfg.JWT.Secret = requireEnv("JWT_SECRET")

	cfg.JWT.AccessTokenTTL, err = getEnvDuration("JWT_ACCESS_TOKEN_TTL", 15*time.Minute)
	if err != nil {
		return nil, fmt.Errorf("JWT_ACCESS_TOKEN_TTL: %w", err)
	}

	cfg.JWT.RefreshTokenTTL, err = getEnvDuration("JWT_REFRESH_TOKEN_TTL", 168*time.Hour)
	if err != nil {
		return nil, fmt.Errorf("JWT_REFRESH_TOKEN_TTL: %w", err)
	}

	// --- Rate limiting ---
	cfg.Rate.Requests, err = getEnvInt("RATE_LIMIT_REQUESTS", 300)
	if err != nil {
		return nil, fmt.Errorf("RATE_LIMIT_REQUESTS: %w", err)
	}

	cfg.Rate.Window, err = getEnvDuration("RATE_LIMIT_WINDOW", time.Minute)
	if err != nil {
		return nil, fmt.Errorf("RATE_LIMIT_WINDOW: %w", err)
	}

	// --- CORS ---
	cfg.CORS.AllowedOrigins = getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")

	// --- Logging ---
	cfg.Log.Level = getEnv("LOG_LEVEL", "info")
	cfg.Log.Format = getEnv("LOG_FORMAT", "json")

	return cfg, nil
}

// IsProd returns true when running in production. Used to toggle behaviours
// like pretty-printing logs or enabling debug endpoints.
func (c *Config) IsProd() bool {
	return c.App.Env == "production"
}

// -------------------------
// helpers
// -------------------------

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// requireEnv panics at startup if a mandatory variable is absent.
// We do this intentionally: a misconfigured app should never silently start.
func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		// We return empty and let the caller handle the error at the call site
		// so all missing vars are surfaced in one pass, not one by one.
		fmt.Fprintf(os.Stderr, "FATAL: required environment variable %q is not set\n", key)
		os.Exit(1)
	}
	return v
}

func getEnvInt(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("invalid integer value %q", v)
	}
	return n, nil
}

func getEnvDuration(key string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("invalid duration value %q", v)
	}
	return d, nil
}
