package rt

import (
	"sync"
	"time"
)

// ------------------- RATE LIMIT -------------------

type RateLimit interface{ Allow(ip string) bool }

type ClientCounter struct {
	windowStart time.Time
	count       int
}

type RateLimiter struct {
	maxPerMinute int
	mu           sync.Mutex
	perIP        map[string]*ClientCounter
}

func NewRateLimiter(maxPerMinute int) *RateLimiter {
	return &RateLimiter{
		maxPerMinute: maxPerMinute,
		perIP:        make(map[string]*ClientCounter),
	}
}

func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	cc, ok := rl.perIP[ip]
	if !ok {
		rl.perIP[ip] = &ClientCounter{windowStart: now.Truncate(time.Minute), count: 1}
		return true
	}
	// nova janela?
	if now.Sub(cc.windowStart) >= time.Minute {
		cc.windowStart = now.Truncate(time.Minute)
		cc.count = 0
	}
	if cc.count >= rl.maxPerMinute {
		return false
	}
	cc.count++
	return true
}

const CreateMaxPerMinute = 30

var Limiter = NewRateLimiter(CreateMaxPerMinute)
