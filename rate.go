package hypixel

import (
	"cmp"
	"context"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type RateLimit struct {
	mu        sync.Mutex
	limit     int
	remaining int
	resetAt   time.Time
}

func (r *RateLimit) Limit() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.limit
}

func (r *RateLimit) Remaining() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.remaining
}

func (r *RateLimit) ResetAt() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.resetAt
}

func (r *RateLimit) String() string {
	r.mu.Lock()
	defer r.mu.Unlock()

	return strconv.Itoa(r.remaining) + " remaining until " + r.resetAt.Format(time.RFC3339)
}

func (r *RateLimit) wait(ctx context.Context) error {
	if r == nil {
		return nil
	}

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		r.mu.Lock()

		d := time.Until(r.resetAt)
		if r.remaining > 0 {
			r.remaining, d = r.remaining-1, 0
		}

		r.mu.Unlock()

		if d <= 0 {
			return nil
		}

		select {
		case <-ctx.Done():
		case <-time.After(d):
		}
	}
}

func (r *RateLimit) update(h http.Header, status int) {
	if r == nil {
		return
	}

	now := time.Now()

	r.mu.Lock()
	defer r.mu.Unlock()

	if n, err := strconv.Atoi(h.Get("Ratelimit-Limit")); err == nil {
		r.limit = n
	}

	if n, err := strconv.Atoi(h.Get("Ratelimit-Remaining")); err == nil {
		r.remaining = max(n, 0)
	}

	retryAfter := h.Get("Retry-After")
	if secs, err := strconv.Atoi(cmp.Or(retryAfter, h.Get("Ratelimit-Reset"))); err == nil {
		r.resetAt = now.Add(time.Duration(secs) * time.Second)
	} else if t, err := http.ParseTime(retryAfter); err == nil {
		r.resetAt = t
	} else if status == http.StatusTooManyRequests {
		r.resetAt = now.Add(time.Second)
	}
}
