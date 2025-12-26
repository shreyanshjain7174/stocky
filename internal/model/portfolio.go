package model

import "github.com/shopspring/decimal"

// Holding represents a user's holding of a particular stock
type Holding struct {
	StockSymbol  string          `json:"stock_symbol"`
	Quantity     decimal.Decimal `json:"quantity"`
	CurrentPrice decimal.Decimal `json:"current_price"`
	ValueINR     decimal.Decimal `json:"value_inr"`
}

// PortfolioResponse represents the user's complete portfolio
type PortfolioResponse struct {
	UserID        string          `json:"user_id"`
	Holdings      []Holding       `json:"holdings"`
	TotalValueINR decimal.Decimal `json:"total_value_inr"`
}

// StatsResponse represents portfolio statistics
type StatsResponse struct {
	UserID                   string                     `json:"user_id"`
	TodayRewards             map[string]decimal.Decimal `json:"today_rewards"`
	CurrentPortfolioValueINR decimal.Decimal            `json:"current_portfolio_value_inr"`
}
