package service

import (
	"math/rand"
	"sync"
	"time"

	"github.com/shopspring/decimal"
	"github.com/shreyanshjain7174/stocky/internal/repository"
	"github.com/sirupsen/logrus"
)

// PriceService defines the interface for getting stock prices
type PriceService interface {
	GetCurrentPrice(symbol string) (decimal.Decimal, error)
	GetAllPrices() (map[string]decimal.Decimal, error)
}

// MockPriceService implements PriceService with random prices
type MockPriceService struct {
	basePrices map[string]float64
	mu         sync.RWMutex
	rand       *rand.Rand
}

// NewMockPriceService creates a new MockPriceService
func NewMockPriceService() *MockPriceService {
	return &MockPriceService{
		basePrices: map[string]float64{
			"RELIANCE":   2450.00,
			"TCS":        3825.00,
			"INFOSYS":    1456.00,
			"HDFCBANK":   1678.00,
			"ICICIBANK":  1245.00,
			"HINDUNILVR": 2534.00,
			"BHARTIARTL": 1567.00,
			"ITC":        465.00,
			"KOTAKBANK":  1876.00,
			"LT":         3456.00,
		},
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// GetCurrentPrice returns a randomized price for the given stock symbol
func (s *MockPriceService) GetCurrentPrice(symbol string) (decimal.Decimal, error) {
	s.mu.RLock()
	basePrice, exists := s.basePrices[symbol]
	s.mu.RUnlock()

	if !exists {
		// Return a default price for unknown symbols
		basePrice = 1000.00
	}

	// Add random variation of ±2%
	variation := (s.rand.Float64() - 0.5) * 0.04 * basePrice
	price := basePrice + variation

	return decimal.NewFromFloat(price).Round(4), nil
}

// GetAllPrices returns randomized prices for all known stocks
func (s *MockPriceService) GetAllPrices() (map[string]decimal.Decimal, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	prices := make(map[string]decimal.Decimal)
	for symbol := range s.basePrices {
		price, _ := s.GetCurrentPrice(symbol)
		prices[symbol] = price
	}

	return prices, nil
}

// PriceUpdater handles periodic price updates
type PriceUpdater struct {
	priceService PriceService
	priceRepo    *repository.PriceRepository
	stockRepo    *repository.StockRepository
	interval     time.Duration
	stopCh       chan struct{}
}

// NewPriceUpdater creates a new PriceUpdater
func NewPriceUpdater(
	priceService PriceService,
	priceRepo *repository.PriceRepository,
	stockRepo *repository.StockRepository,
	interval time.Duration,
) *PriceUpdater {
	return &PriceUpdater{
		priceService: priceService,
		priceRepo:    priceRepo,
		stockRepo:    stockRepo,
		interval:     interval,
		stopCh:       make(chan struct{}),
	}
}

// Start starts the periodic price update job
func (u *PriceUpdater) Start() {
	logrus.Infof("Starting price updater with interval: %v", u.interval)

	// Run immediately on start
	u.updatePrices()

	ticker := time.NewTicker(u.interval)
	go func() {
		for {
			select {
			case <-ticker.C:
				u.updatePrices()
			case <-u.stopCh:
				ticker.Stop()
				logrus.Info("Price updater stopped")
				return
			}
		}
	}()
}

// Stop stops the price updater
func (u *PriceUpdater) Stop() {
	close(u.stopCh)
}

// updatePrices fetches and saves current prices for all stocks
func (u *PriceUpdater) updatePrices() {
	stocks, err := u.stockRepo.GetAllActive()
	if err != nil {
		logrus.WithError(err).Error("Failed to get active stocks for price update")
		return
	}

	for _, stock := range stocks {
		price, err := u.priceService.GetCurrentPrice(stock.Symbol)
		if err != nil {
			logrus.WithError(err).WithField("symbol", stock.Symbol).Error("Failed to get price")
			continue
		}

		if err := u.priceRepo.SavePrice(stock.Symbol, price); err != nil {
			logrus.WithError(err).WithField("symbol", stock.Symbol).Error("Failed to save price")
			continue
		}

		logrus.WithFields(logrus.Fields{
			"symbol": stock.Symbol,
			"price":  price.String(),
		}).Debug("Price updated")
	}

	logrus.Info("Price update completed")
}
