package cache

import (
	"sync"
	"time"

	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

// CachedPrice represents a cached price with timestamp
type CachedPrice struct {
	Price    decimal.Decimal
	CachedAt time.Time
}

// PriceCache provides thread-safe in-memory caching for stock prices
type PriceCache struct {
	prices map[string]CachedPrice
	mutex  sync.RWMutex
	ttl    time.Duration
}

// NewPriceCache creates a new PriceCache with the specified TTL
func NewPriceCache(ttl time.Duration) *PriceCache {
	return &PriceCache{
		prices: make(map[string]CachedPrice),
		ttl:    ttl,
	}
}

// Get retrieves a price from the cache
// Returns the price and true if found and not expired, otherwise returns zero and false
func (c *PriceCache) Get(symbol string) (decimal.Decimal, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	cached, exists := c.prices[symbol]
	if !exists {
		return decimal.Zero, false
	}

	// Check if expired
	if time.Since(cached.CachedAt) > c.ttl {
		return decimal.Zero, false
	}

	return cached.Price, true
}

// Set stores a price in the cache
func (c *PriceCache) Set(symbol string, price decimal.Decimal) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.prices[symbol] = CachedPrice{
		Price:    price,
		CachedAt: time.Now(),
	}

	logrus.WithFields(logrus.Fields{
		"symbol": symbol,
		"price":  price.String(),
	}).Debug("Price cached")
}

// SetAll stores multiple prices in the cache
func (c *PriceCache) SetAll(prices map[string]decimal.Decimal) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	now := time.Now()
	for symbol, price := range prices {
		c.prices[symbol] = CachedPrice{
			Price:    price,
			CachedAt: now,
		}
	}

	logrus.WithField("count", len(prices)).Debug("Multiple prices cached")
}

// Invalidate removes a specific price from the cache
func (c *PriceCache) Invalidate(symbol string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	delete(c.prices, symbol)
}

// InvalidateAll clears the entire cache
func (c *PriceCache) InvalidateAll() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.prices = make(map[string]CachedPrice)
	logrus.Debug("Price cache cleared")
}

// Size returns the number of cached prices
func (c *PriceCache) Size() int {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return len(c.prices)
}

// GetAll returns all cached prices (including potentially expired ones)
func (c *PriceCache) GetAll() map[string]decimal.Decimal {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	result := make(map[string]decimal.Decimal)
	for symbol, cached := range c.prices {
		if time.Since(cached.CachedAt) <= c.ttl {
			result[symbol] = cached.Price
		}
	}

	return result
}
