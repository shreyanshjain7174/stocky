package repository

import (
	"database/sql"
	"time"

	_ "github.com/lib/pq"
	"github.com/shreyanshjain7174/stocky/internal/config"
	"github.com/sirupsen/logrus"
)

// NewDB creates a new database connection pool
func NewDB(cfg *config.DatabaseConfig) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.ConnectionString())
	if err != nil {
		return nil, err
	}

	// Configure connection pool for read-heavy workload
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Verify connection
	if err := db.Ping(); err != nil {
		return nil, err
	}

	logrus.Info("Database connection established")
	return db, nil
}
