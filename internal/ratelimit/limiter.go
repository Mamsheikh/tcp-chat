package ratelimit

import (
	"sync"
	"time"
)

type RateLimiter struct {
	tokens     chan struct{}
	ticker     *time.Ticker
	done       chan struct{}
	once       sync.Once
	refillTime time.Duration
}

func NewRateLimiter(rateLimit int, refillTime time.Duration) *RateLimiter {
	rl := &RateLimiter{
		tokens:     make(chan struct{}, rateLimit),
		refillTime: refillTime,
		ticker:     time.NewTicker(refillTime),
		done:       make(chan struct{}),
	}

	for range rateLimit {
		rl.tokens <- struct{}{}
	}

	go rl.startRefill()
	return rl
}

func (rl *RateLimiter) startRefill() {
	for {
		select {
		case <-rl.done:
			return
		case <-rl.ticker.C:
			select {
			case rl.tokens <- struct{}{}:
			default:
			}
		}
	}
}
func (rl *RateLimiter) Allow() bool {
	select {
	case <-rl.tokens:
		return true
	default:
		return false
	}
}

func (rl *RateLimiter) Stop() {
	rl.once.Do(func() {
		rl.ticker.Stop()
		close(rl.done)
	})
}
