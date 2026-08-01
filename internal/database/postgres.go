// Package database handles database connection setup and health checking.
package database

import (
	"context"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/Arozaa/taskflow-pro/internal/config"
)

// NewPostgres creates a GORM DB connection with a properly tuned
// connection pool. Returns error if the DB is unreachable.
//
// Why connection pooling?
// Each DB connection is expensive (~2MB RAM, OS socket).
// A pool reuses connections instead of opening a new one per request.
// MaxOpenConns prevents overwhelming the DB with connections.
// MaxIdleConns prevents keeping too many connections open when idle.
// ConnMaxLifetime prevents stale connections that break after a network blip.
func NewPostgres(cfg config.DatabaseConfig, env string) (*gorm.DB, error) {
	// GORM log level: in production we only log slow queries and errors.
	// In development we log all SQL for debugging.
	logLevel := gormlogger.Error
	if env == "development" {
		logLevel = gormlogger.Info
	}

	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger: gormlogger.Default.LogMode(logLevel),
		// NowFunc ensures all timestamps use UTC, regardless of server timezone.
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
		// DisableForeignKeyConstraintWhenMigrating: false — we DO want FK constraints.
		// PrepareStmt caches prepared statements, reducing parse overhead per query.
		PrepareStmt: true,
	})
	if err != nil {
		return nil, fmt.Errorf("connecting to postgres: %w", err)
	}

	// Get the underlying *sql.DB to configure the connection pool.
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("getting underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// Verify the connection works before the app starts accepting requests.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("pinging postgres: %w", err)
	}

	return db, nil
}
