package service

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"github.com/shreyanshjain7174/stocky/internal/cache"
	"github.com/shreyanshjain7174/stocky/internal/model"
	"github.com/shreyanshjain7174/stocky/internal/repository"
)

// PortfolioService handles portfolio-related business logic
type PortfolioService struct {
	rewardRepo    *repository.RewardRepository
	userRepo      *repository.UserRepository
	priceRepo     *repository.PriceRepository
	ledgerService *LedgerService
	priceService  PriceService
	priceCache    *cache.PriceCache
}

// NewPortfolioService creates a new PortfolioService
func NewPortfolioService(
	rewardRepo *repository.RewardRepository,
	userRepo *repository.UserRepository,
	priceRepo *repository.PriceRepository,
	ledgerService *LedgerService,
	priceService PriceService,
	priceCache *cache.PriceCache,
) *PortfolioService {
	return &PortfolioService{
		rewardRepo:    rewardRepo,
		userRepo:      userRepo,
		priceRepo:     priceRepo,
		ledgerService: ledgerService,
		priceService:  priceService,
		priceCache:    priceCache,
	}
}

// GetTodayStocks returns today's rewards for a user
func (s *PortfolioService) GetTodayStocks(userID string) (*model.TodayStocksResponse, error) {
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

	date := time.Now().Format("2006-01-02")
	if len(rewards) > 0 {
		date = rewards[0].CreatedAt.Format("2006-01-02")
	}

	return &model.TodayStocksResponse{
		UserID:  userID,
		Date:    date,
		Rewards: rewards,
	}, nil
}

// GetHistoricalINR returns historical INR values for a user's portfolio
func (s *PortfolioService) GetHistoricalINR(userID string) (*model.HistoricalINRResponse, error) {
	// Verify user exists
	exists, err := s.userRepo.Exists(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to verify user: %w", err)
	}
	if !exists {
		return nil, ErrUserNotFound
	}

	// Get all historical rewards (before today)
	rewards, err := s.rewardRepo.GetHistoricalByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get historical rewards: %w", err)
	}

	// Group rewards by date and calculate daily holdings
	dailyHoldings := make(map[string]map[string]decimal.Decimal) // date -> stock -> quantity

	for _, reward := range rewards {
		date := reward.CreatedAt.Format("2006-01-02")
		if dailyHoldings[date] == nil {
			dailyHoldings[date] = make(map[string]decimal.Decimal)
		}
		current := dailyHoldings[date][reward.StockSymbol]
		dailyHoldings[date][reward.StockSymbol] = current.Add(reward.Quantity)
	}

	// Calculate cumulative holdings and INR values for each date
	var history []model.DailyINRValue
	cumulativeHoldings := make(map[string]decimal.Decimal)

	// Get unique dates sorted
	dates := make([]string, 0, len(dailyHoldings))
	for date := range dailyHoldings {
		dates = append(dates, date)
	}

	// Sort dates (simple string sort works for YYYY-MM-DD format)
	for i := 0; i < len(dates)-1; i++ {
		for j := i + 1; j < len(dates); j++ {
			if dates[i] > dates[j] {
				dates[i], dates[j] = dates[j], dates[i]
			}
		}
	}

	for _, date := range dates {
		// Add day's rewards to cumulative holdings
		for symbol, qty := range dailyHoldings[date] {
			cumulativeHoldings[symbol] = cumulativeHoldings[symbol].Add(qty)
		}

		// Calculate total INR value using end-of-day prices
		parsedDate, _ := time.Parse("2006-01-02", date)
		totalValue := decimal.Zero

		for symbol, qty := range cumulativeHoldings {
			price, err := s.priceRepo.GetPriceAtDate(symbol, parsedDate)
			if err != nil || price.Equal(decimal.Zero) {
				// Use price at reward time if no historical price available
				continue
			}
			totalValue = totalValue.Add(qty.Mul(price))
		}

		history = append(history, model.DailyINRValue{
			Date:          date,
			TotalINRValue: totalValue.Round(4),
		})
	}

	// Reverse to show most recent first
	for i, j := 0, len(history)-1; i < j; i, j = i+1, j-1 {
		history[i], history[j] = history[j], history[i]
	}

	return &model.HistoricalINRResponse{
		UserID:  userID,
		History: history,
	}, nil
}

// GetStats returns portfolio statistics for a user
func (s *PortfolioService) GetStats(userID string) (*model.StatsResponse, error) {
	// Verify user exists
	exists, err := s.userRepo.Exists(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to verify user: %w", err)
	}
	if !exists {
		return nil, ErrUserNotFound
	}

	// Get today's rewards grouped by stock
	todayRewards, err := s.rewardRepo.GetTodayRewardsByStock(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get today's rewards: %w", err)
	}

	if todayRewards == nil {
		todayRewards = make(map[string]decimal.Decimal)
	}

	// Get current portfolio from ledger
	portfolio, err := s.ledgerService.GetUserPortfolio(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get portfolio: %w", err)
	}

	// Calculate current portfolio value
	totalValue := decimal.Zero
	for symbol, qty := range portfolio {
		price, err := s.getCurrentPrice(symbol)
		if err != nil {
			continue
		}
		totalValue = totalValue.Add(qty.Mul(price))
	}

	return &model.StatsResponse{
		UserID:                   userID,
		TodayRewards:             todayRewards,
		CurrentPortfolioValueINR: totalValue.Round(4),
	}, nil
}

// GetPortfolio returns detailed portfolio holdings for a user
func (s *PortfolioService) GetPortfolio(userID string) (*model.PortfolioResponse, error) {
	// Verify user exists
	exists, err := s.userRepo.Exists(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to verify user: %w", err)
	}
	if !exists {
		return nil, ErrUserNotFound
	}

	// Get portfolio from ledger
	portfolioMap, err := s.ledgerService.GetUserPortfolio(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get portfolio: %w", err)
	}

	// Build holdings with current prices
	var holdings []model.Holding
	totalValue := decimal.Zero

	for symbol, qty := range portfolioMap {
		price, err := s.getCurrentPrice(symbol)
		if err != nil {
			price = decimal.Zero
		}

		value := qty.Mul(price)
		holdings = append(holdings, model.Holding{
			StockSymbol:  symbol,
			Quantity:     qty,
			CurrentPrice: price,
			ValueINR:     value.Round(4),
		})
		totalValue = totalValue.Add(value)
	}

	return &model.PortfolioResponse{
		UserID:        userID,
		Holdings:      holdings,
		TotalValueINR: totalValue.Round(4),
	}, nil
}

// getCurrentPrice gets price from cache or fetches from service
func (s *PortfolioService) getCurrentPrice(symbol string) (decimal.Decimal, error) {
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
