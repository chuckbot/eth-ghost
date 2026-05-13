package eth

import (
	"math/big"
	"sync"
)

type GasOracle struct {
	mu           sync.RWMutex
	lastPrices   []*big.Int
	averagePrice *big.Int
	windowSize   int
}

func NewGasOracle(windowSize int) *GasOracle {
	return &GasOracle{
		lastPrices:   make([]*big.Int, 0, windowSize),
		averagePrice: big.NewInt(0),
		windowSize:   windowSize,
	}
}

// UpdatePrice add a new gas price and recalculates the average (thread-safe)
func (g *GasOracle) UpdatePrice(newPrice *big.Int) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Keep only the last N prices
	if len(g.lastPrices) >= g.windowSize {
		g.lastPrices = g.lastPrices[1:]
	}
	g.lastPrices = append(g.lastPrices, newPrice)

	// Calculate average
	sum := big.NewInt(0)
	for _, p := range g.lastPrices {
		sum.Add(sum, p)
	}
	
	if len(g.lastPrices) > 0 {
		g.averagePrice.Div(sum, big.NewInt(int64(len(g.lastPrices))))
	}
}

// GetAverage returns the current average (thread-safe)
func (g *GasOracle) GetAverage() *big.Int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return new(big.Int).Set(g.averagePrice)
}