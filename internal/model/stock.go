package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// Stock represents a stock symbol
type Stock struct {
	Symbol    string    `json:"symbol"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

// PriceHistory represents a historical price record
type PriceHistory struct {
	ID          string          `json:"id"`
	StockSymbol string          `json:"stock_symbol"`
	Price       decimal.Decimal `json:"price"`
	RecordedAt  time.Time       `json:"recorded_at"`
}

// StockPrice represents current price info for a stock
type StockPrice struct {
	Symbol string          `json:"symbol"`
	Price  decimal.Decimal `json:"price"`
}
