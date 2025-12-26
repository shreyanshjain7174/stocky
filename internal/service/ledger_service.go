package service

import (
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/shreyanshjain7174/stocky/internal/model"
	"github.com/shreyanshjain7174/stocky/internal/repository"
	"github.com/sirupsen/logrus"
)

// LedgerService handles double-entry ledger operations
type LedgerService struct {
	db          *sql.DB
	ledgerRepo  *repository.LedgerRepository
	accountRepo *repository.AccountRepository
}

// NewLedgerService creates a new LedgerService
func NewLedgerService(
	db *sql.DB,
	ledgerRepo *repository.LedgerRepository,
	accountRepo *repository.AccountRepository,
) *LedgerService {
	return &LedgerService{
		db:          db,
		ledgerRepo:  ledgerRepo,
		accountRepo: accountRepo,
	}
}

// RecordRewardTransaction creates double-entry ledger entries for a stock reward
func (s *LedgerService) RecordRewardTransaction(reward *model.Reward) error {
	transactionID := uuid.New().String()
	stockValue := reward.Quantity.Mul(reward.PriceAtReward)
	fees := model.CalculateFees(stockValue)

	logrus.WithFields(logrus.Fields{
		"transaction_id": transactionID,
		"reward_id":      reward.ID,
		"stock_value":    stockValue.String(),
		"fees":           fees.Total.String(),
	}).Info("Recording reward transaction")

	// Get or create user's stock account
	userStockAccount, err := s.accountRepo.GetOrCreate(&reward.UserID, model.AccountTypeUserStock, &reward.StockSymbol)
	if err != nil {
		return fmt.Errorf("failed to get user stock account: %w", err)
	}

	// Get system accounts
	companyCashAccount, err := s.accountRepo.GetSystemAccount(model.AccountTypeCompanyCash)
	if err != nil {
		return fmt.Errorf("failed to get company cash account: %w", err)
	}

	brokerageAccount, err := s.accountRepo.GetSystemAccount(model.AccountTypeBrokerageFee)
	if err != nil {
		return fmt.Errorf("failed to get brokerage account: %w", err)
	}

	sttAccount, err := s.accountRepo.GetSystemAccount(model.AccountTypeSTT)
	if err != nil {
		return fmt.Errorf("failed to get STT account: %w", err)
	}

	gstAccount, err := s.accountRepo.GetSystemAccount(model.AccountTypeGST)
	if err != nil {
		return fmt.Errorf("failed to get GST account: %w", err)
	}

	// Create ledger entries
	entries := []model.LedgerEntry{
		// CREDIT: User receives stock units
		{
			TransactionID: transactionID,
			AccountID:     userStockAccount.ID,
			EntryType:     model.EntryTypeCredit,
			StockQuantity: reward.Quantity,
			INRAmount:     decimal.Zero,
			Description:   fmt.Sprintf("Stock reward: %s units of %s", reward.Quantity.String(), reward.StockSymbol),
			RewardID:      &reward.ID,
		},
		// DEBIT: Company pays for stock purchase
		{
			TransactionID: transactionID,
			AccountID:     companyCashAccount.ID,
			EntryType:     model.EntryTypeDebit,
			StockQuantity: decimal.Zero,
			INRAmount:     stockValue,
			Description:   fmt.Sprintf("Stock purchase for reward: %s", reward.ID),
			RewardID:      &reward.ID,
		},
		// DEBIT: Brokerage fee
		{
			TransactionID: transactionID,
			AccountID:     brokerageAccount.ID,
			EntryType:     model.EntryTypeDebit,
			StockQuantity: decimal.Zero,
			INRAmount:     fees.Brokerage,
			Description:   fmt.Sprintf("Brokerage fee for reward: %s", reward.ID),
			RewardID:      &reward.ID,
		},
		// DEBIT: STT
		{
			TransactionID: transactionID,
			AccountID:     sttAccount.ID,
			EntryType:     model.EntryTypeDebit,
			StockQuantity: decimal.Zero,
			INRAmount:     fees.STT,
			Description:   fmt.Sprintf("STT for reward: %s", reward.ID),
			RewardID:      &reward.ID,
		},
		// DEBIT: GST
		{
			TransactionID: transactionID,
			AccountID:     gstAccount.ID,
			EntryType:     model.EntryTypeDebit,
			StockQuantity: decimal.Zero,
			INRAmount:     fees.GST,
			Description:   fmt.Sprintf("GST for reward: %s", reward.ID),
			RewardID:      &reward.ID,
		},
	}

	// Save all entries
	if err := s.ledgerRepo.CreateEntries(entries); err != nil {
		return fmt.Errorf("failed to create ledger entries: %w", err)
	}

	return nil
}

// GetUserPortfolio returns the user's stock holdings from the ledger
func (s *LedgerService) GetUserPortfolio(userID string) (map[string]decimal.Decimal, error) {
	return s.ledgerRepo.GetUserPortfolio(userID)
}

// VerifyLedgerBalance verifies that the ledger is balanced
func (s *LedgerService) VerifyLedgerBalance() (bool, decimal.Decimal, error) {
	balance, err := s.ledgerRepo.VerifyBalance()
	if err != nil {
		return false, decimal.Zero, err
	}
	return balance.Equal(decimal.Zero), balance, nil
}
