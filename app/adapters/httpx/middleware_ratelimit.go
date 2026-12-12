package httpx

import (
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

const (
	defaultRateLimitBurst  = 10
	defaultRateLimitWindow = time.Minute
	minCleanupInterval     = 5 * time.Minute
)

type RateLimitConfig struct {
	Burst  int
	Window time.Duration
	Clock  clock.Clock
}

type tokenBucket struct {
	tokens float64
	last   time.Time
}

// RateLimiter is a simple in-memory per-key token bucket rate limiter.
type RateLimiter struct {
	mu          sync.Mutex
	buckets     map[string]*tokenBucket
	burst       float64
	ratePerSec  float64
	ttl         time.Duration
	lastCleanup time.Time
	clock       clock.Clock
}

func NewRateLimiter(cfg RateLimitConfig) *RateLimiter {
	burst := cfg.Burst
	if burst <= 0 {
		burst = defaultRateLimitBurst
	}
	window := cfg.Window
	if window <= 0 {
		window = defaultRateLimitWindow
	}
	clk := cfg.Clock
	if clk == nil {
		clk = clock.System()
	}

	ttl := max(window*2, minCleanupInterval)
	return &RateLimiter{
		buckets:     make(map[string]*tokenBucket),
		burst:       float64(burst),
		ratePerSec:  float64(burst) / window.Seconds(),
		ttl:         ttl,
		lastCleanup: clk.Now(),
		clock:       clk,
	}
}

func (l *RateLimiter) Allow(key string) (bool, time.Duration) {
	now := l.clock.Now()

	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastCleanup) >= l.ttl {
		for k, b := range l.buckets {
			if now.Sub(b.last) >= l.ttl {
				delete(l.buckets, k)
			}
		}
		l.lastCleanup = now
	}

	b, ok := l.buckets[key]
	if !ok {
		l.buckets[key] = &tokenBucket{
			tokens: l.burst - 1,
			last:   now,
		}
		return true, 0
	}

	if elapsed := now.Sub(b.last).Seconds(); elapsed > 0 {
		b.tokens = math.Min(l.burst, b.tokens+elapsed*l.ratePerSec)
		b.last = now
	}

	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}

	waitSeconds := math.Ceil((1 - b.tokens) / l.ratePerSec)
	if waitSeconds < 1 {
		waitSeconds = 1
	}
	return false, time.Duration(waitSeconds) * time.Second
}

func (l *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		allowed, retryAfter := l.Allow(c.ClientIP())
		if !allowed {
			c.Header("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
			Fail(c, ErrRateLimited)
			c.Abort()
			return
		}
		c.Next()
	}
}
