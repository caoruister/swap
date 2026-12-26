package metrics

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRegistryRender(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	r := New()
	r.start = now
	r.now = func() time.Time { return now.Add(10 * time.Second) }

	r.ObserveHTTP("POST", "/v1/quotes", 200, 150*time.Millisecond)
	r.ObserveHTTP("POST", "/v1/quotes", 200, 250*time.Millisecond)
	r.ObserveHTTP("GET", "/v1/chains", 200, 50*time.Millisecond)
	r.ObserveHTTP("GET", "/v1/quotes", 429, time.Millisecond)
	r.IncRateLimited()
	r.ObserveProvider("lifi", "quote", 200*time.Millisecond, nil)
	r.ObserveProvider("lifi", "quote", time.Second, errors.New("boom"))
	r.ObserveProviderOutcome("lifi", "quote", 100*time.Millisecond, ProviderOutcomeBusiness)
	r.ObserveProvider("jupiter", "build", 50*time.Millisecond, nil)

	out := r.Render(3, []string{"rango", "lifi"})
	checks := []string{
		"swap_uptime_seconds 10.000",
		`swap_http_requests_total{method="GET",path="/v1/chains",status="200"} 1`,
		`swap_http_requests_total{method="POST",path="/v1/quotes",status="200"} 2`,
		`swap_http_requests_total{method="GET",path="/v1/quotes",status="429"} 1`,
		`swap_http_request_duration_seconds_sum{method="POST",path="/v1/quotes"} 0.400000`,
		`swap_http_request_duration_seconds_count{method="POST",path="/v1/quotes"} 2`,
		"swap_rate_limited_requests_total 1",
		"swap_tracking_records 3",
		`swap_crosschain_provider_info{provider="lifi"} 1`,
		`swap_crosschain_provider_info{provider="rango"} 1`,
		`swap_provider_requests_total{provider="lifi",operation="quote",outcome="ok"} 1`,
		`swap_provider_requests_total{provider="lifi",operation="quote",outcome="error"} 1`,
		`swap_provider_requests_total{provider="lifi",operation="quote",outcome="business"} 1`,
		`swap_provider_requests_total{provider="jupiter",operation="build",outcome="ok"} 1`,
		`swap_provider_request_duration_seconds_sum{provider="lifi",operation="quote"} 1.300000`,
		`swap_provider_request_duration_seconds_count{provider="lifi",operation="quote"} 3`,
	}
	for _, want := range checks {
		if !strings.Contains(out, want) {
			t.Errorf("metrics output missing %q\n%s", want, out)
		}
	}
	if strings.Index(out, `provider="lifi"`) > strings.Index(out, `provider="rango"`) {
		t.Error("providers should be sorted")
	}
	if r.Render(0, nil) == "" {
		t.Error("expected render output")
	}
	stats := r.ProviderStats()
	if stats["lifi"]["quote"].Requests != 3 || stats["lifi"]["quote"].Errors != 1 || stats["lifi"]["quote"].BusinessErrors != 1 {
		t.Fatalf("provider stats = %+v", stats)
	}
	var nilRegistry *Registry
	nilRegistry.ObserveHTTP("GET", "/", 200, time.Second)
	nilRegistry.IncRateLimited()
	nilRegistry.ObserveProvider("lifi", "quote", time.Second, nil)
	if nilRegistry.Render(0, nil) != "" {
		t.Error("nil registry render should be empty")
	}
	if len(nilRegistry.ProviderStats()) != 0 {
		t.Error("nil registry provider stats should be empty")
	}
}

func TestProviderDurationPercentiles(t *testing.T) {
	r := New()
	for i := 1; i <= 100; i++ {
		r.ObserveProvider("lifi", "quote", time.Duration(i)*10*time.Millisecond, nil)
	}
	stats := r.ProviderStats()["lifi"]["quote"]
	if stats.Requests != 100 || stats.DurationCount != 100 {
		t.Fatalf("stats = %+v", stats)
	}
	if stats.DurationP50Seconds != 0.5 {
		t.Errorf("p50 = %v seconds, want 0.5", stats.DurationP50Seconds)
	}
	if stats.DurationP95Seconds != 0.95 {
		t.Errorf("p95 = %v seconds, want 0.95", stats.DurationP95Seconds)
	}

	r.ObserveProvider("lifi", "other", time.Second, nil)
	other := r.ProviderStats()["lifi"]["other"]
	if other.DurationP50Seconds != 1 || other.DurationP95Seconds != 1 {
		t.Errorf("single-sample percentiles = %+v", other)
	}

	start := r.StartedAt()
	if start.IsZero() {
		t.Fatal("StartedAt returned zero time")
	}
	var nilRegistry *Registry
	if !nilRegistry.StartedAt().IsZero() {
		t.Error("nil registry StartedAt should be zero")
	}
}

func TestProviderDurationSamplesAreBounded(t *testing.T) {
	r := New()
	for i := 1; i <= providerDurationSampleLimit+20; i++ {
		r.ObserveProvider("lifi", "quote", time.Duration(i)*time.Millisecond, nil)
	}
	stats := r.ProviderStats()["lifi"]["quote"]
	if stats.DurationCount != providerDurationSampleLimit+20 {
		t.Fatalf("duration count = %d, want %d", stats.DurationCount, providerDurationSampleLimit+20)
	}
	// The latest 512 samples range from 21ms to 532ms: p50 = 276ms, p95 = 507ms.
	if stats.DurationP50Seconds != 0.276 || stats.DurationP95Seconds != 0.507 {
		t.Fatalf("p50/p95 = %v/%v, want 0.276/0.507", stats.DurationP50Seconds, stats.DurationP95Seconds)
	}
}

func TestLabelValueEscaping(t *testing.T) {
	got := labelValue("a\"b\\c\nd")
	want := `"a\"b\\c\nd"`
	if got != want {
		t.Fatalf("labelValue = %s want %s", got, want)
	}
}
