package service

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/shreyanshjain7174/stocky/internal/cache"
	"github.com/shreyanshjain7174/stocky/internal/model"
	"github.com/shreyanshjain7174/stocky/internal/repository"
	"github.com/sirupsen/logrus"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrStockNotFound     = errors.New("stock symbol not found or inactive")
	ErrInvalidQuantity   = errors.New("quantity must be greater than zero")
	ErrInvalidReason     = errors.New("invalid reward reason")
)

// RewardService handles reward business logic
type RewardService struct {
	rewardRepo    *repository.RewardRepository
	userRepo      *repository.UserRepository
	stockRepo     *repository.StockRepository
	ledgerService *LedgerService
	priceService  PriceService
	priceCache    *cache.PriceCache
}

// NewRewardService creates a new RewardService
func NewRewardService(
	rewardRepo *repository.RewardRepository,
	userRepo *repository.UserRepository,
	stockRepo *repository.StockRepository,
	ledgerService *LedgerService,
	priceService PriceService,
	priceCache *cache.PriceCache,
) *RewardService {
	return &RewardService{
		rewardRepo:    rewardRepo,
		userRepo:      userRepo,
		stockRepo:     stockRepo,
		ledgerService: ledgerService,
		priceService:  priceService,
		priceCache:    priceCache,
	}
}

// CreateReward creates a new stock reward
func (s *RewardService) CreateReward(req *model.RewardRequest) (*model.RewardResponse, error) {
	// Validate request
	if err := s.validateRewardRequest(req); err != nil {
		return nil, err
	}

	// Check for idempotency
	if req.IdempotencyKey != nil && *req.IdempotencyKey != "" {
		existingReward, err := s.rewardRepo.GetByIdempotencyKey(*req.IdempotencyKey)
		if err != nil {
			return nil, fmt.Errorf("failed to check idempotency: %w", err)
		}
		if existingReward != nil {
			logrus.WithField("idempotency_key", *req.IdempotencyKey).Info("Returning existing reward (idempotent)")
			return s.toRewardResponse(existingReward), nil
		}
	}

	// Verify user exists
	exists, err := s.userRepo.Exists(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to verify user: %w", err)
	}
	if !exists {
		return nil, ErrUserNotFound
	}

	// Verify stock exists and is active
	exists, err = s.stockRepo.Exists(req.StockSymbol)
	if err != nil {
		return nil, fmt.Errorf("failed to verify stock: %w", err)
	}
	if !exists {
		return nil, ErrStockNotFound
	}

	// Get current price (from cache or service)
	price, err := s.getCurrentPrice(req.StockSymbol)
	if err != nil {
		return nil, fmt.Errorf("failed to get current price: %w", err)
	}

	// Create reward
	reward := &model.Reward{
		ID:             uuid.New().String(),
		UserID:         req.UserID,
		StockSymbol:    req.StockSymbol,
		Quantity:       req.Quantity,
		PriceAtReward:  price,
		Reason:         req.Reason,
		IdempotencyKey: req.IdempotencyKey,
	}

	// Save reward
	if err := s.rewardRepo.Create(reward); err != nil {
		return nil, fmt.Errorf("failed to create reward: %w", err)
	}

	// Record ledger entries
	if err := s.ledgerService.RecordRewardTransaction(reward); err != nil {
		logrus.WithError(err).Error("Failed to record ledger entries")
		// Don't fail the request, but log the error
		// In production, this would trigger a reconciliation process
	}

	logrus.WithFields(logrus.Fields{
		"reward_id":    reward.ID,
		"user_id":      reward.UserID,
		"stock_symbol": reward.StockSymbol,
		"quantity":     reward.Quantity.String(),
		"price":        reward.PriceAtReward.String(),
	}).Info("Reward created successfully")

	return s.toRewardResponse(reward), nil
}

// GetTodayRewards returns today's rewards for a user
func (s *RewardService) GetTodayRewards(userID string) (*model.TodayStocksResponse, error) {
	// Verify user exists
	exists, err := s.userRepo.Exists(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to verify user: %w", err)
	}
	if !exists {
		return nil, ErrUserNotFound
	}

	rewards, err := s.rewardRepo.GetTodayByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get today's rewards: %w", err)
	}

	if rewards == nil {
		rewards = []model.Reward{}
	}

	return &model.TodayStocksResponse{
		UserID:  userID,
		Date:    rewards[0].CreatedAt.Format("2006-01-02"),
		Rewards: rewards,
	}, nil
}

// validateRewardRequest validates the reward request
func (s *RewardService) validateRewardRequest(req *model.RewardRequest) error {
	if req.Quantity.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidQuantity
	}

	validReasons := map[model.RewardReason]bool{
		model.RewardReasonOnboarding: true,
		model.RewardReasonReferral:   true,
		model.RewardReasonMilestone:  true,
		model.RewardReasonTrading:    true,
		model.RewardReasonBonus:      true,
	}

	if !validReasons[req.Reason] {
		return ErrInvalidReason
	}

	return nil
}

// getCurrentPrice gets price from cache or fetches from service
func (s *RewardService) getCurrentPrice(symbol string) (decimal.Decimal, error) {
	// Try cache first
	if price, ok := s.priceCache.Get(symbol); ok {
		return price, nil
	}

	// Fetch from service
	price, err := s.priceService.GetCurrentPrice(symbol)
	if err != nil {
		return decimal.Zero, err
	}

	// Update cache
	s.priceCache.Set(symbol, price)

	return price, nil
}

// toRewardResponse converts a Reward to RewardResponse
func (s *RewardService) toRewardResponse(reward *model.Reward) *model.RewardResponse {
	return &model.RewardResponse{
		RewardID:      reward.ID,
		UserID:        reward.UserID,
		StockSymbol:   reward.StockSymbol,
		Quantity:      reward.Quantity,
		PriceAtReward: reward.PriceAtReward,
		TotalValueINR: reward.TotalValueINR(),
		CreatedAt:     reward.CreatedAt,
	}
}
