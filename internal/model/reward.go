package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// RewardReason represents the reason for a reward
type RewardReason string

const (
	RewardReasonOnboarding RewardReason = "ONBOARDING"
	RewardReasonReferral   RewardReason = "REFERRAL"
	RewardReasonMilestone  RewardReason = "MILESTONE"
	RewardReasonTrading    RewardReason = "TRADING"
	RewardReasonBonus      RewardReason = "BONUS"
)

// Reward represents a stock reward given to a user
type Reward struct {
	ID             string          `json:"reward_id"`
	UserID         string          `json:"user_id"`
	StockSymbol    string          `json:"stock_symbol"`
	Quantity       decimal.Decimal `json:"quantity"`
	PriceAtReward  decimal.Decimal `json:"price_at_reward"`
	Reason         RewardReason    `json:"reason"`
	IdempotencyKey *string         `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}

// TotalValueINR calculates the total INR value of the reward
func (r *Reward) TotalValueINR() decimal.Decimal {
	return r.Quantity.Mul(r.PriceAtReward)
}

// RewardRequest represents the request to create a reward
type RewardRequest struct {
	UserID         string          `json:"user_id" binding:"required"`
	StockSymbol    string          `json:"stock_symbol" binding:"required"`
	Quantity       decimal.Decimal `json:"quantity" binding:"required"`
	Reason         RewardReason    `json:"reason" binding:"required"`
	IdempotencyKey *string         `json:"idempotency_key,omitempty"`
}

// RewardResponse represents the response after creating a reward
type RewardResponse struct {
	RewardID      string          `json:"reward_id"`
	UserID        string          `json:"user_id"`
	StockSymbol   string          `json:"stock_symbol"`
	Quantity      decimal.Decimal `json:"quantity"`
	PriceAtReward decimal.Decimal `json:"price_at_reward"`
	TotalValueINR decimal.Decimal `json:"total_value_inr"`
	CreatedAt     time.Time       `json:"created_at"`
}

// TodayStocksResponse represents today's rewards for a user
type TodayStocksResponse struct {
	UserID  string    `json:"user_id"`
	Date    string    `json:"date"`
	Rewards []Reward  `json:"rewards"`
}

// DailyINRValue represents the INR value of holdings for a single day
type DailyINRValue struct {
	Date          string          `json:"date"`
	TotalINRValue decimal.Decimal `json:"total_inr_value"`
}

// HistoricalINRResponse represents historical INR values
type HistoricalINRResponse struct {
	UserID  string          `json:"user_id"`
	History []DailyINRValue `json:"history"`
}
