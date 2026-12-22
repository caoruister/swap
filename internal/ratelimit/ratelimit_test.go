package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterAllowsThenDeniesAndResets(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := New(2, time.Minute)
	l.now = func() time.Time { return now }

	if ok, remaining, _ := l.Allow("1.2.3.4"); !ok || remaining != 1 {
		t.Fatalf("first Allow = (%v, %d), want (true, 1)", ok, remaining)
	}
	if ok, remaining, _ := l.Allow("1.2.3.4"); !ok || remaining != 0 {
		t.Fatalf("second Allow = (%v, %d), want (true, 0)", ok, remaining)
	}
	if ok, remaining, retry := l.Allow("1.2.3.4"); ok || remaining != 0 || retry != time.Minute {
		t.Fatalf("third Allow = (%v, %d, %v), want (false, 0, 1m)", ok, remaining, retry)
	}
	if ok, _, retry := l.Allow("5.6.7.8"); !ok || retry != 0 {
		t.Fatalf("other key Allow = (%v, %v), want allowed", ok, retry)
	}

	now = now.Add(time.Minute)
	if ok, remaining, _ := l.Allow("1.2.3.4"); !ok || remaining != 1 {
		t.Fatalf("after reset Allow = (%v, %d), want (true, 1)", ok, remaining)
	}
}

func TestLimiterDisabledAndDefaults(t *testing.T) {
	if ok, remaining, _ := New(0, time.Minute).Allow("key"); !ok || remaining != -1 {
		t.Fatalf("disabled limiter = (%v, %d)", ok, remaining)
	}
	var nilLimiter *Limiter
	if ok, _, _ := nilLimiter.Allow("key"); !ok {
		t.Fatal("nil limiter should allow")
	}
	if nilLimiter.Limit() != 0 || nilLimiter.Window() != 0 {
		t.Fatal("nil limiter accessors should be zero")
	}
	l := New(-1, 0)
	if l.Limit() != 0 || l.Window() != time.Minute {
		t.Fatalf("normalized limiter = (%d, %v)", l.Limit(), l.Window())
	}
}

func TestLimiterCleanupExpiredBuckets(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := New(1, time.Minute)
	l.now = func() time.Time { return now }
	l.maxBuckets = 2
	l.Allow("a")
	l.Allow("b")
	if len(l.buckets) != 2 {
		t.Fatalf("buckets = %d want 2", len(l.buckets))
	}
	now = now.Add(2 * time.Minute)
	l.Allow("c")
	if _, ok := l.buckets["a"]; ok {
		t.Fatal("expired bucket a should be cleaned")
	}
	if len(l.buckets) != 1 {
		t.Fatalf("buckets after cleanup = %d want 1", len(l.buckets))
	}
}
