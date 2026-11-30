package hypixel

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestUpdate_Throttle(t *testing.T) {
	t.Parallel()

	r := &RateLimit{}
	start := time.Now()

	r.update(http.Header{}, http.StatusTooManyRequests)

	if r.remaining != 0 || !r.resetAt.After(start) {
		t.Errorf("got remaining=%d resetAt=%v; want 0 and a reset after %v", r.remaining, r.resetAt, start)
	}
}

func TestUpdate_ResetHeader(t *testing.T) {
	t.Parallel()

	r := &RateLimit{}
	start := time.Now()

	r.update(http.Header{"Ratelimit-Reset": {"2"}}, http.StatusOK)

	want := start.Add(2 * time.Second)
	if r.resetAt.Before(start) || r.resetAt.After(want.Add(50*time.Millisecond)) {
		t.Errorf("resetAt=%v; want between %v and %v", r.resetAt, start, want.Add(50*time.Millisecond))
	}
}

func TestUpdate_RemainingHeader(t *testing.T) {
	t.Parallel()

	r := &RateLimit{}
	r.update(http.Header{"Ratelimit-Remaining": {"5"}}, http.StatusOK)

	if r.remaining != 5 {
		t.Errorf("got remaining=%d; want 5", r.remaining)
	}
}

func TestString(t *testing.T) {
	t.Parallel()

	r := &RateLimit{remaining: 3, resetAt: time.Date(2025, 5, 18, 12, 0, 0, 0, time.UTC)}

	s := r.String()
	if !strings.Contains(s, "3 remaining") || !strings.Contains(s, r.resetAt.Format(time.RFC3339)) {
		t.Errorf("String() = %q; want to contain remaining and timestamp", s)
	}
}

func TestWait_NoWaitOnPositive(t *testing.T) {
	t.Parallel()

	r := &RateLimit{remaining: 1, resetAt: time.Now().Add(time.Minute)}
	before := time.Now()

	if err := r.wait(t.Context()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if time.Since(before) > 50*time.Millisecond {
		t.Errorf("wait slept unexpectedly")
	}
}

func TestWait_NoWaitOnPastReset(t *testing.T) {
	t.Parallel()

	r := &RateLimit{resetAt: time.Now().Add(-time.Minute)}
	before := time.Now()

	if err := r.wait(t.Context()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if time.Since(before) > 50*time.Millisecond {
		t.Errorf("wait slept for past reset")
	}
}
