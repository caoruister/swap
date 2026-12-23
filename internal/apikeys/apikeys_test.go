package apikeys

import (
	"strings"
	"testing"
	"time"
)

func TestParseKeys(t *testing.T) {
	keys, err := ParseKeys("partner-key-123:partner:30, another-key-456, third-key-789::5")
	if err != nil {
		t.Fatalf("ParseKeys: %v", err)
	}
	if len(keys) != 3 {
		t.Fatalf("keys = %+v", keys)
	}
	if keys[0].Label != "partner" || keys[0].RateLimitRPM != 30 {
		t.Fatalf("first key = %+v", keys[0])
	}
	if keys[1].Label != "key-2" || keys[1].RateLimitRPM != 0 {
		t.Fatalf("second key = %+v", keys[1])
	}
	if keys[2].Label != "key-3" || keys[2].RateLimitRPM != 5 {
		t.Fatalf("third key = %+v", keys[2])
	}

	for _, raw := range []string{
		"short:label",
		"valid-key-123:label:abc",
		"valid-key-123:label:0",
		"valid-key-123:dup,another-key-456:dup",
		"valid-key-123:label,valid-key-123:other",
	} {
		if _, err := ParseKeys(raw); err == nil {
			t.Fatalf("ParseKeys(%q) expected error", raw)
		}
	}
}

func TestRegistryAuthenticateAndUsage(t *testing.T) {
	keys, err := ParseKeys("partner-key-123:partner:2,anonymous-key-456:backup")
	if err != nil {
		t.Fatalf("ParseKeys: %v", err)
	}
	r := New(keys, 10, time.Minute)
	key, ok := r.Authenticate("partner-key-123")
	if !ok || key.Label != "partner" {
		t.Fatalf("authenticate = %+v %v", key, ok)
	}
	if _, ok := r.Authenticate("wrong-key"); ok {
		t.Fatal("wrong key authenticated")
	}
	if r.Keys() != 2 {
		t.Fatalf("Keys = %d", r.Keys())
	}

	r.Record("partner", "/v1/quotes", 200)
	r.Record("partner", "/v1/swap/build", 400)
	r.Record("partner", "/v1/chains", 200)
	usage, ok := r.UsageForKey("partner")
	if !ok {
		t.Fatal("missing partner usage")
	}
	if usage.Requests != 3 || usage.Errors != 1 || usage.Quotes != 1 || usage.Builds != 1 || usage.RateLimitRPM != 2 {
		t.Fatalf("usage = %+v", usage)
	}
	if usage.LastUsedAt == nil {
		t.Fatal("LastUsedAt not set")
	}
	all := r.Usage()
	if len(all) != 2 || all[0].Label != "backup" || all[1].Label != "partner" {
		t.Fatalf("usage order = %+v", all)
	}

	metrics := r.PrometheusMetrics()
	for _, want := range []string{
		`swap_api_key_requests_total{label="partner",outcome="ok"} 2`,
		`swap_api_key_requests_total{label="partner",outcome="error"} 1`,
		`swap_api_key_quotes_total{label="partner"} 1`,
		`swap_api_key_builds_total{label="partner"} 1`,
	} {
		if !strings.Contains(metrics, want) {
			t.Errorf("metrics missing %q\n%s", want, metrics)
		}
	}
}

func TestRegistryPerKeyRateLimit(t *testing.T) {
	keys, err := ParseKeys("partner-key-123:partner:2,backup-key-456:backup:5")
	if err != nil {
		t.Fatalf("ParseKeys: %v", err)
	}
	r := New(keys, 100, time.Minute)
	partner, _ := r.Authenticate("partner-key-123")
	backup, _ := r.Authenticate("backup-key-456")
	for i := 0; i < 2; i++ {
		if allowed, _, _ := r.Allow(partner); !allowed {
			t.Fatalf("partner request %d denied", i+1)
		}
	}
	if allowed, remaining, retry := r.Allow(partner); allowed || remaining != 0 || retry <= 0 {
		t.Fatalf("partner third request allowed=%v remaining=%d retry=%v", allowed, remaining, retry)
	}
	if allowed, _, _ := r.Allow(backup); !allowed {
		t.Fatal("backup key should have its own quota")
	}
}
