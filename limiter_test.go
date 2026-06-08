package main

import (
	"testing"
	"time"
)

func TestRateLimiterAllowsWithinLimit(t *testing.T) {
	limiter := NewRateLimiter(3, time.Minute)
	ip := "127.0.0.1"

	for i := 0; i < 3; i++ {
		if !limiter.Allow(ip) {
			t.Fatalf("expected request %d to be allowed", i+1)
		}
	}

	if limiter.Allow(ip) {
		t.Fatal("expected fourth request to be denied")
	}
}

func TestRateLimiterResetsAfterWindow(t *testing.T) {
	limiter := NewRateLimiter(2, 100*time.Millisecond)
	ip := "127.0.0.1"

	if !limiter.Allow(ip) || !limiter.Allow(ip) {
		t.Fatal("expected first two requests to be allowed")
	}

	time.Sleep(120 * time.Millisecond)

	if !limiter.Allow(ip) {
		t.Fatal("expected request after window to be allowed")
	}
}
