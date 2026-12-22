package metrics

import (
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
	var nilRegistry *Registry
	nilRegistry.ObserveHTTP("GET", "/", 200, time.Second)
	nilRegistry.IncRateLimited()
	if nilRegistry.Render(0, nil) != "" {
		t.Error("nil registry render should be empty")
	}
}

func TestLabelValueEscaping(t *testing.T) {
	got := labelValue("a\"b\\c\nd")
	want := `"a\"b\\c\nd"`
	if got != want {
		t.Fatalf("labelValue = %s want %s", got, want)
	}
}
