package services

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// CircuitBreaker implements circuit breaker pattern for ERPNext calls
type CircuitBreaker struct {
	mu              sync.RWMutex
	maxFailures     int
	timeout         time.Duration
	resetTimeout    time.Duration
	state           CircuitState
	failures        int
	lastFailureTime time.Time
}

type CircuitState int

const (
	Closed CircuitState = iota
	Open
	HalfOpen
)

func NewCircuitBreaker(maxFailures int, timeout, resetTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		maxFailures:  maxFailures,
		timeout:      timeout,
		resetTimeout: resetTimeout,
		state:        Closed,
	}
}

func (cb *CircuitBreaker) Call(ctx context.Context, fn func() error) error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	// Check if circuit should be reset to closed
	if cb.state == Open && time.Since(cb.lastFailureTime) > cb.resetTimeout {
		cb.state = HalfOpen
		cb.failures = 0
		log.Printf("🔧 Circuit breaker reset to HalfOpen state")
	}

	// If circuit is open, fail fast
	if cb.state == Open {
		return fmt.Errorf("circuit breaker is open")
	}

	// Create a context with timeout
	ctxWithTimeout, cancel := context.WithTimeout(ctx, cb.timeout)
	defer cancel()

	// Execute function with timeout
	errChan := make(chan error, 1)
	go func() {
		errChan <- fn()
	}()

	select {
	case err := <-errChan:
		if err != nil {
			cb.recordFailure()
			return err
		}
		cb.recordSuccess()
		return nil
	case <-ctxWithTimeout.Done():
		cb.recordFailure()
		return fmt.Errorf("operation timed out after %v", cb.timeout)
	}
}

func (cb *CircuitBreaker) recordSuccess() {
	cb.failures = 0
	if cb.state == HalfOpen {
		cb.state = Closed
		log.Printf("✅ Circuit breaker reset to Closed state")
	}
}

func (cb *CircuitBreaker) recordFailure() {
	cb.failures++
	cb.lastFailureTime = time.Now()

	if cb.failures >= cb.maxFailures {
		cb.state = Open
		log.Printf("⚠️ Circuit breaker opened due to %d failures", cb.failures)
	}
}

func (cb *CircuitBreaker) IsOpen() bool {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state == Open
}

// CompanyAbbreviationCache manages caching of company abbreviations
type CompanyAbbreviationCache struct {
	cache map[string]CachedAbbreviation
	mu    sync.RWMutex
	ttl   time.Duration
}

type CachedAbbreviation struct {
	Value     string
	CachedAt  time.Time
	IsFailure bool // Whether this is a cached failure (fallback)
}

func NewCompanyAbbreviationCache(ttl time.Duration) *CompanyAbbreviationCache {
	return &CompanyAbbreviationCache{
		cache: make(map[string]CachedAbbreviation),
		ttl:   ttl,
	}
}

func (c *CompanyAbbreviationCache) Get(companyName string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if cached, exists := c.cache[companyName]; exists {
		// Check if cache is still valid
		if time.Since(cached.CachedAt) < c.ttl {
			return cached.Value, true
		}
		// Cache expired, remove it
		delete(c.cache, companyName)
	}
	return "", false
}

func (c *CompanyAbbreviationCache) Set(companyName, abbreviation string, isFailure bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache[companyName] = CachedAbbreviation{
		Value:     abbreviation,
		CachedAt:  time.Now(),
		IsFailure: isFailure,
	}
}

func (c *CompanyAbbreviationCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache = make(map[string]CachedAbbreviation)
}

func (c *CompanyAbbreviationCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.cache)
}
