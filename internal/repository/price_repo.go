package repository

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
	"github.com/shreyanshjain7174/stocky/internal/model"
)

// PriceRepository handles price history data access
type PriceRepository struct {
	db *sql.DB
}

// NewPriceRepository creates a new PriceRepository
func NewPriceRepository(db *sql.DB) *PriceRepository {
	return &PriceRepository{db: db}
}

// SavePrice saves a price record
func (r *PriceRepository) SavePrice(stockSymbol string, price decimal.Decimal) error {
	query := `
		INSERT INTO price_history (stock_symbol, price)
		VALUES ($1, $2)
	`

	_, err := r.db.Exec(query, stockSymbol, price)
	return err
}

// GetLatestPrice gets the most recent price for a stock
func (r *PriceRepository) GetLatestPrice(stockSymbol string) (decimal.Decimal, error) {
	query := `
		SELECT price
		FROM price_history
		WHERE stock_symbol = $1
		ORDER BY recorded_at DESC
		LIMIT 1
	`

	var price decimal.Decimal
	err := r.db.QueryRow(query, stockSymbol).Scan(&price)
	if err != nil {
		if err == sql.ErrNoRows {
			return decimal.Zero, nil
		}
		return decimal.Zero, err
	}

	return price, nil
}

// GetAllLatestPrices gets the latest prices for all stocks
func (r *PriceRepository) GetAllLatestPrices() (map[string]decimal.Decimal, error) {
	query := `
		SELECT DISTINCT ON (stock_symbol) stock_symbol, price
		FROM price_history
		ORDER BY stock_symbol, recorded_at DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	prices := make(map[string]decimal.Decimal)
	for rows.Next() {
		var symbol string
		var price decimal.Decimal
		if err := rows.Scan(&symbol, &price); err != nil {
			return nil, err
		}
		prices[symbol] = price
	}

	return prices, rows.Err()
}

// GetPriceAtDate gets the price for a stock at a specific date (end of day)
func (r *PriceRepository) GetPriceAtDate(stockSymbol string, date time.Time) (decimal.Decimal, error) {
	query := `
		SELECT price
		FROM price_history
		WHERE stock_symbol = $1
		  AND recorded_at <= $2
		ORDER BY recorded_at DESC
		LIMIT 1
	`

	endOfDay := time.Date(date.Year(), date.Month(), date.Day(), 23, 59, 59, 0, date.Location())

	var price decimal.Decimal
	err := r.db.QueryRow(query, stockSymbol, endOfDay).Scan(&price)
	if err != nil {
		if err == sql.ErrNoRows {
			return decimal.Zero, nil
		}
		return decimal.Zero, err
	}

	return price, nil
}

// GetPriceHistory gets price history for a stock
func (r *PriceRepository) GetPriceHistory(stockSymbol string, limit int) ([]model.PriceHistory, error) {
	query := `
		SELECT id, stock_symbol, price, recorded_at
		FROM price_history
		WHERE stock_symbol = $1
		ORDER BY recorded_at DESC
		LIMIT $2
	`

	rows, err := r.db.Query(query, stockSymbol, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []model.PriceHistory
	for rows.Next() {
		var ph model.PriceHistory
		if err := rows.Scan(&ph.ID, &ph.StockSymbol, &ph.Price, &ph.RecordedAt); err != nil {
			return nil, err
		}
		history = append(history, ph)
	}

	return history, rows.Err()
}
