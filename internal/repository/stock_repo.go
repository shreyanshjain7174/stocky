package repository

import (
	"database/sql"

	"github.com/shreyanshjain7174/stocky/internal/model"
)

// StockRepository handles stock data access
type StockRepository struct {
	db *sql.DB
}

// NewStockRepository creates a new StockRepository
func NewStockRepository(db *sql.DB) *StockRepository {
	return &StockRepository{db: db}
}

// GetBySymbol retrieves a stock by symbol
func (r *StockRepository) GetBySymbol(symbol string) (*model.Stock, error) {
	query := `
		SELECT symbol, name, is_active, created_at
		FROM stocks
		WHERE symbol = $1
	`

	var stock model.Stock
	err := r.db.QueryRow(query, symbol).Scan(
		&stock.Symbol,
		&stock.Name,
		&stock.IsActive,
		&stock.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &stock, nil
}

// GetAllActive retrieves all active stocks
func (r *StockRepository) GetAllActive() ([]model.Stock, error) {
	query := `
		SELECT symbol, name, is_active, created_at
		FROM stocks
		WHERE is_active = true
		ORDER BY symbol
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stocks []model.Stock
	for rows.Next() {
		var stock model.Stock
		if err := rows.Scan(&stock.Symbol, &stock.Name, &stock.IsActive, &stock.CreatedAt); err != nil {
			return nil, err
		}
		stocks = append(stocks, stock)
	}

	return stocks, rows.Err()
}

// Exists checks if a stock symbol exists and is active
func (r *StockRepository) Exists(symbol string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM stocks WHERE symbol = $1 AND is_active = true)`
	var exists bool
	err := r.db.QueryRow(query, symbol).Scan(&exists)
	return exists, err
}
