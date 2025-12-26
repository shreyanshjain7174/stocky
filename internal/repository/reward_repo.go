package repository

import (
	"database/sql"
	"time"

	"github.com/shopspring/decimal"
	"github.com/shreyanshjain7174/stocky/internal/model"
)

// RewardRepository handles reward data access
type RewardRepository struct {
	db *sql.DB
}

// NewRewardRepository creates a new RewardRepository
func NewRewardRepository(db *sql.DB) *RewardRepository {
	return &RewardRepository{db: db}
}

// Create creates a new reward
func (r *RewardRepository) Create(reward *model.Reward) error {
	query := `
		INSERT INTO rewards (id, user_id, stock_symbol, quantity, price_at_reward, reason, idempotency_key, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING created_at
	`

	return r.db.QueryRow(
		query,
		reward.ID,
		reward.UserID,
		reward.StockSymbol,
		reward.Quantity,
		reward.PriceAtReward,
		reward.Reason,
		reward.IdempotencyKey,
		time.Now(),
	).Scan(&reward.CreatedAt)
}

// GetByID retrieves a reward by ID
func (r *RewardRepository) GetByID(id string) (*model.Reward, error) {
	query := `
		SELECT id, user_id, stock_symbol, quantity, price_at_reward, reason, idempotency_key, created_at
		FROM rewards
		WHERE id = $1
	`

	var reward model.Reward
	err := r.db.QueryRow(query, id).Scan(
		&reward.ID,
		&reward.UserID,
		&reward.StockSymbol,
		&reward.Quantity,
		&reward.PriceAtReward,
		&reward.Reason,
		&reward.IdempotencyKey,
		&reward.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &reward, nil
}

// GetByIdempotencyKey retrieves a reward by idempotency key
func (r *RewardRepository) GetByIdempotencyKey(key string) (*model.Reward, error) {
	query := `
		SELECT id, user_id, stock_symbol, quantity, price_at_reward, reason, idempotency_key, created_at
		FROM rewards
		WHERE idempotency_key = $1
	`

	var reward model.Reward
	err := r.db.QueryRow(query, key).Scan(
		&reward.ID,
		&reward.UserID,
		&reward.StockSymbol,
		&reward.Quantity,
		&reward.PriceAtReward,
		&reward.Reason,
		&reward.IdempotencyKey,
		&reward.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &reward, nil
}

// GetTodayByUserID retrieves today's rewards for a user
func (r *RewardRepository) GetTodayByUserID(userID string) ([]model.Reward, error) {
	query := `
		SELECT id, user_id, stock_symbol, quantity, price_at_reward, reason, idempotency_key, created_at
		FROM rewards
		WHERE user_id = $1
		  AND created_at >= CURRENT_DATE
		  AND created_at < CURRENT_DATE + INTERVAL '1 day'
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rewards []model.Reward
	for rows.Next() {
		var reward model.Reward
		if err := rows.Scan(
			&reward.ID,
			&reward.UserID,
			&reward.StockSymbol,
			&reward.Quantity,
			&reward.PriceAtReward,
			&reward.Reason,
			&reward.IdempotencyKey,
			&reward.CreatedAt,
		); err != nil {
			return nil, err
		}
		rewards = append(rewards, reward)
	}

	return rewards, rows.Err()
}

// GetTodayRewardsByStock retrieves today's rewards grouped by stock for a user
func (r *RewardRepository) GetTodayRewardsByStock(userID string) (map[string]decimal.Decimal, error) {
	query := `
		SELECT stock_symbol, SUM(quantity) as total_quantity
		FROM rewards
		WHERE user_id = $1
		  AND created_at >= CURRENT_DATE
		  AND created_at < CURRENT_DATE + INTERVAL '1 day'
		GROUP BY stock_symbol
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]decimal.Decimal)
	for rows.Next() {
		var symbol string
		var quantity decimal.Decimal
		if err := rows.Scan(&symbol, &quantity); err != nil {
			return nil, err
		}
		result[symbol] = quantity
	}

	return result, rows.Err()
}

// GetHistoricalByUserID retrieves all rewards before today for a user
func (r *RewardRepository) GetHistoricalByUserID(userID string) ([]model.Reward, error) {
	query := `
		SELECT id, user_id, stock_symbol, quantity, price_at_reward, reason, idempotency_key, created_at
		FROM rewards
		WHERE user_id = $1
		  AND created_at < CURRENT_DATE
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rewards []model.Reward
	for rows.Next() {
		var reward model.Reward
		if err := rows.Scan(
			&reward.ID,
			&reward.UserID,
			&reward.StockSymbol,
			&reward.Quantity,
			&reward.PriceAtReward,
			&reward.Reason,
			&reward.IdempotencyKey,
			&reward.CreatedAt,
		); err != nil {
			return nil, err
		}
		rewards = append(rewards, reward)
	}

	return rewards, rows.Err()
}

// GetAllByUserID retrieves all rewards for a user
func (r *RewardRepository) GetAllByUserID(userID string) ([]model.Reward, error) {
	query := `
		SELECT id, user_id, stock_symbol, quantity, price_at_reward, reason, idempotency_key, created_at
		FROM rewards
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rewards []model.Reward
	for rows.Next() {
		var reward model.Reward
		if err := rows.Scan(
			&reward.ID,
			&reward.UserID,
			&reward.StockSymbol,
			&reward.Quantity,
			&reward.PriceAtReward,
			&reward.Reason,
			&reward.IdempotencyKey,
			&reward.CreatedAt,
		); err != nil {
			return nil, err
		}
		rewards = append(rewards, reward)
	}

	return rewards, rows.Err()
}
