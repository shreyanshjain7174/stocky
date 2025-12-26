package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// AccountType represents the type of account in the ledger
type AccountType string

const (
	AccountTypeUserStock    AccountType = "USER_STOCK"
	AccountTypeCompanyCash  AccountType = "COMPANY_CASH"
	AccountTypeBrokerageFee AccountType = "BROKERAGE_FEE"
	AccountTypeSTT          AccountType = "STT"
	AccountTypeGST          AccountType = "GST"
)

// EntryType represents debit or credit
type EntryType string

const (
	EntryTypeDebit  EntryType = "DEBIT"
	EntryTypeCredit EntryType = "CREDIT"
)

// Account represents a ledger account
type Account struct {
	ID          string      `json:"id"`
	UserID      *string     `json:"user_id,omitempty"`
	AccountType AccountType `json:"account_type"`
	StockSymbol *string     `json:"stock_symbol,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
}

// LedgerEntry represents a single entry in the double-entry ledger
type LedgerEntry struct {
	ID            string          `json:"id"`
	TransactionID string          `json:"transaction_id"`
	AccountID     string          `json:"account_id"`
	EntryType     EntryType       `json:"entry_type"`
	StockQuantity decimal.Decimal `json:"stock_quantity"`
	INRAmount     decimal.Decimal `json:"inr_amount"`
	Description   string          `json:"description"`
	RewardID      *string         `json:"reward_id,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
}

// Transaction represents a complete transaction with multiple entries
type Transaction struct {
	ID        string        `json:"id"`
	Entries   []LedgerEntry `json:"entries"`
	CreatedAt time.Time     `json:"created_at"`
}

// Fees represents the various fees for a stock transaction
type Fees struct {
	Brokerage decimal.Decimal `json:"brokerage"`
	STT       decimal.Decimal `json:"stt"`
	GST       decimal.Decimal `json:"gst"`
	Total     decimal.Decimal `json:"total"`
}

// CalculateFees calculates fees based on stock value
func CalculateFees(stockValue decimal.Decimal) Fees {
	// Brokerage: 0.2% of stock value
	brokerage := stockValue.Mul(decimal.NewFromFloat(0.002))

	// STT (Securities Transaction Tax): 0.1% of stock value
	stt := stockValue.Mul(decimal.NewFromFloat(0.001))

	// GST: 18% of brokerage
	gst := brokerage.Mul(decimal.NewFromFloat(0.18))

	// Total fees
	total := brokerage.Add(stt).Add(gst)

	return Fees{
		Brokerage: brokerage.Round(4),
		STT:       stt.Round(4),
		GST:       gst.Round(4),
		Total:     total.Round(4),
	}
}
