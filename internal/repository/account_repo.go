package repository

import (
	"database/sql"

	"github.com/shreyanshjain7174/stocky/internal/model"
)

// AccountRepository handles account data access
type AccountRepository struct {
	db *sql.DB
}

// NewAccountRepository creates a new AccountRepository
func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

// GetOrCreate gets an existing account or creates a new one
func (r *AccountRepository) GetOrCreate(userID *string, accountType model.AccountType, stockSymbol *string) (*model.Account, error) {
	// First, try to get existing account
	account, err := r.Get(userID, accountType, stockSymbol)
	if err != nil {
		return nil, err
	}
	if account != nil {
		return account, nil
	}

	// Create new account
	return r.Create(userID, accountType, stockSymbol)
}

// Get retrieves an account by user, type, and stock symbol
func (r *AccountRepository) Get(userID *string, accountType model.AccountType, stockSymbol *string) (*model.Account, error) {
	var query string
	var args []interface{}

	if userID == nil {
		query = `
			SELECT id, user_id, account_type, stock_symbol, created_at
			FROM accounts
			WHERE user_id IS NULL AND account_type = $1 AND stock_symbol IS NOT DISTINCT FROM $2
		`
		args = []interface{}{accountType, stockSymbol}
	} else {
		query = `
			SELECT id, user_id, account_type, stock_symbol, created_at
			FROM accounts
			WHERE user_id = $1 AND account_type = $2 AND stock_symbol IS NOT DISTINCT FROM $3
		`
		args = []interface{}{*userID, accountType, stockSymbol}
	}

	var account model.Account
	err := r.db.QueryRow(query, args...).Scan(
		&account.ID,
		&account.UserID,
		&account.AccountType,
		&account.StockSymbol,
		&account.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &account, nil
}

// Create creates a new account
func (r *AccountRepository) Create(userID *string, accountType model.AccountType, stockSymbol *string) (*model.Account, error) {
	query := `
		INSERT INTO accounts (user_id, account_type, stock_symbol)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, account_type, stock_symbol, created_at
	`

	var account model.Account
	err := r.db.QueryRow(query, userID, accountType, stockSymbol).Scan(
		&account.ID,
		&account.UserID,
		&account.AccountType,
		&account.StockSymbol,
		&account.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &account, nil
}

// GetByID retrieves an account by ID
func (r *AccountRepository) GetByID(id string) (*model.Account, error) {
	query := `
		SELECT id, user_id, account_type, stock_symbol, created_at
		FROM accounts
		WHERE id = $1
	`

	var account model.Account
	err := r.db.QueryRow(query, id).Scan(
		&account.ID,
		&account.UserID,
		&account.AccountType,
		&account.StockSymbol,
		&account.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &account, nil
}

// GetSystemAccount retrieves a system account (null user_id)
func (r *AccountRepository) GetSystemAccount(accountType model.AccountType) (*model.Account, error) {
	return r.Get(nil, accountType, nil)
}
