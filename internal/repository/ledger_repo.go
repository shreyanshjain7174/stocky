package repository

import (
	"database/sql"

	"github.com/shopspring/decimal"
	"github.com/shreyanshjain7174/stocky/internal/model"
)

// LedgerRepository handles ledger data access
type LedgerRepository struct {
	db *sql.DB
}

// NewLedgerRepository creates a new LedgerRepository
func NewLedgerRepository(db *sql.DB) *LedgerRepository {
	return &LedgerRepository{db: db}
}

// CreateEntry creates a new ledger entry
func (r *LedgerRepository) CreateEntry(entry *model.LedgerEntry) error {
	query := `
		INSERT INTO ledger_entries (transaction_id, account_id, entry_type, stock_quantity, inr_amount, description, reward_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	return r.db.QueryRow(
		query,
		entry.TransactionID,
		entry.AccountID,
		entry.EntryType,
		entry.StockQuantity,
		entry.INRAmount,
		entry.Description,
		entry.RewardID,
	).Scan(&entry.ID, &entry.CreatedAt)
}

// CreateEntries creates multiple ledger entries in a transaction
func (r *LedgerRepository) CreateEntries(entries []model.LedgerEntry) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO ledger_entries (transaction_id, account_id, entry_type, stock_quantity, inr_amount, description, reward_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	stmt, err := tx.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for i := range entries {
		err := stmt.QueryRow(
			entries[i].TransactionID,
			entries[i].AccountID,
			entries[i].EntryType,
			entries[i].StockQuantity,
			entries[i].INRAmount,
			entries[i].Description,
			entries[i].RewardID,
		).Scan(&entries[i].ID, &entries[i].CreatedAt)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetEntriesByTransactionID retrieves all entries for a transaction
func (r *LedgerRepository) GetEntriesByTransactionID(transactionID string) ([]model.LedgerEntry, error) {
	query := `
		SELECT id, transaction_id, account_id, entry_type, stock_quantity, inr_amount, description, reward_id, created_at
		FROM ledger_entries
		WHERE transaction_id = $1
		ORDER BY created_at
	`

	rows, err := r.db.Query(query, transactionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []model.LedgerEntry
	for rows.Next() {
		var entry model.LedgerEntry
		if err := rows.Scan(
			&entry.ID,
			&entry.TransactionID,
			&entry.AccountID,
			&entry.EntryType,
			&entry.StockQuantity,
			&entry.INRAmount,
			&entry.Description,
			&entry.RewardID,
			&entry.CreatedAt,
		); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}

	return entries, rows.Err()
}

// GetUserStockBalance gets the stock balance for a user's stock account
func (r *LedgerRepository) GetUserStockBalance(userID string, stockSymbol string) (decimal.Decimal, error) {
	query := `
		SELECT COALESCE(
			SUM(CASE WHEN le.entry_type = 'CREDIT' THEN le.stock_quantity ELSE -le.stock_quantity END),
			0
		)
		FROM ledger_entries le
		JOIN accounts a ON le.account_id = a.id
		WHERE a.user_id = $1
		  AND a.account_type = 'USER_STOCK'
		  AND a.stock_symbol = $2
	`

	var balance decimal.Decimal
	err := r.db.QueryRow(query, userID, stockSymbol).Scan(&balance)
	return balance, err
}

// GetUserPortfolio gets all stock balances for a user
func (r *LedgerRepository) GetUserPortfolio(userID string) (map[string]decimal.Decimal, error) {
	query := `
		SELECT a.stock_symbol,
		       COALESCE(SUM(CASE WHEN le.entry_type = 'CREDIT' THEN le.stock_quantity ELSE -le.stock_quantity END), 0) as balance
		FROM ledger_entries le
		JOIN accounts a ON le.account_id = a.id
		WHERE a.user_id = $1
		  AND a.account_type = 'USER_STOCK'
		GROUP BY a.stock_symbol
		HAVING SUM(CASE WHEN le.entry_type = 'CREDIT' THEN le.stock_quantity ELSE -le.stock_quantity END) > 0
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	portfolio := make(map[string]decimal.Decimal)
	for rows.Next() {
		var symbol string
		var balance decimal.Decimal
		if err := rows.Scan(&symbol, &balance); err != nil {
			return nil, err
		}
		portfolio[symbol] = balance
	}

	return portfolio, rows.Err()
}

// VerifyBalance verifies that debits equal credits for all transactions
func (r *LedgerRepository) VerifyBalance() (decimal.Decimal, error) {
	query := `
		SELECT COALESCE(
			SUM(CASE WHEN entry_type = 'CREDIT' THEN inr_amount ELSE -inr_amount END),
			0
		)
		FROM ledger_entries
	`

	var balance decimal.Decimal
	err := r.db.QueryRow(query).Scan(&balance)
	return balance, err
}
