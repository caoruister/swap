// Package metrics collects lightweight Prometheus-style process metrics.
package metrics

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

type httpKey struct {
	method string
	path   string
	status int
}

type routeKey struct {
	method string
	path   string
}

type providerKey struct {
	provider  string
	operation string
	outcome   string
}

type providerOpKey struct {
	provider  string
	operation string
}

// Provider operation outcomes recorded by ObserveProviderOutcome.
const (
	ProviderOutcomeOK       = "ok"
	ProviderOutcomeError    = "error"
	ProviderOutcomeBusiness = "business"
)

// ProviderStats summarizes observed provider calls for one operation.
// BusinessErrors counts request-level rejections (amount limits, unsupported
// pairs) that are part of normal provider operation: they stay in Requests but
// not in Errors, so availability reflects provider health.
type ProviderStats struct {
	Requests           uint64  `json:"requests"`
	Errors             uint64  `json:"errors"`
	BusinessErrors     uint64  `json:"business_errors,omitempty"`
	DurationSum        float64 `json:"duration_sum_seconds"`
	DurationCount      uint64  `json:"duration_count"`
	DurationP50Seconds float64 `json:"duration_p50_seconds,omitempty"`
	DurationP95Seconds float64 `json:"duration_p95_seconds,omitempty"`
}

// providerDurationSampleLimit bounds the recent latency samples kept per
// provider operation for percentile estimates.
const providerDurationSampleLimit = 512

// Registry stores counters and duration summaries.
type Registry struct {
	mu                    sync.Mutex
	start                 time.Time
	now                   func() time.Time
	requests              map[httpKey]uint64
	durationSum           map[routeKey]float64
	durationCount         map[routeKey]uint64
	providerRequests      map[providerKey]uint64
	providerDurationSum   map[providerOpKey]float64
	providerDurationCount map[providerOpKey]uint64
	providerDurations     map[providerOpKey][]float64
	rateLimited           uint64
}

// New returns an empty registry.
func New() *Registry {
	now := time.Now
	return &Registry{
		start:                 now(),
		now:                   now,
		requests:              make(map[httpKey]uint64),
		durationSum:           make(map[routeKey]float64),
		durationCount:         make(map[routeKey]uint64),
		providerRequests:      make(map[providerKey]uint64),
		providerDurationSum:   make(map[providerOpKey]float64),
		providerDurationCount: make(map[providerOpKey]uint64),
		providerDurations:     make(map[providerOpKey][]float64),
	}
}

// StartedAt reports when the registry started collecting counters.
func (r *Registry) StartedAt() time.Time {
	if r == nil {
		return time.Time{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.start
}

// ObserveHTTP records one completed HTTP request.
func (r *Registry) ObserveHTTP(method, path string, status int, duration time.Duration) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests[httpKey{method: method, path: path, status: status}]++
	key := routeKey{method: method, path: path}
	r.durationSum[key] += duration.Seconds()
	r.durationCount[key]++
}

// IncRateLimited records a request rejected by the rate limiter.
func (r *Registry) IncRateLimited() {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rateLimited++
}

// ObserveProvider records one completed provider operation.
func (r *Registry) ObserveProvider(provider, operation string, duration time.Duration, err error) {
	outcome := ProviderOutcomeOK
	if err != nil {
		outcome = ProviderOutcomeError
	}
	r.ObserveProviderOutcome(provider, operation, duration, outcome)
}

// ObserveProviderOutcome records one completed provider operation with an
// explicit outcome (ok, error or business). Unknown outcomes are treated as
// errors so unexpected failures are never hidden.
func (r *Registry) ObserveProviderOutcome(provider, operation string, duration time.Duration, outcome string) {
	if r == nil {
		return
	}
	provider = strings.TrimSpace(provider)
	operation = strings.TrimSpace(operation)
	outcome = strings.TrimSpace(outcome)
	if provider == "" || operation == "" {
		return
	}
	switch outcome {
	case ProviderOutcomeOK, ProviderOutcomeError, ProviderOutcomeBusiness:
	default:
		if outcome == "" {
			outcome = ProviderOutcomeOK
		} else {
			outcome = ProviderOutcomeError
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providerRequests[providerKey{provider: provider, operation: operation, outcome: outcome}]++
	key := providerOpKey{provider: provider, operation: operation}
	r.providerDurationSum[key] += duration.Seconds()
	r.providerDurationCount[key]++
	samples := r.providerDurations[key]
	if len(samples) >= providerDurationSampleLimit {
		copy(samples, samples[1:])
		samples = samples[:len(samples)-1]
	}
	r.providerDurations[key] = append(samples, duration.Seconds())
}

// ProviderStats returns a snapshot of provider operation counters.
func (r *Registry) ProviderStats() map[string]map[string]ProviderStats {
	result := make(map[string]map[string]ProviderStats)
	if r == nil {
		return result
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	values := make(map[string]map[string]*ProviderStats)
	get := func(provider, operation string) *ProviderStats {
		if values[provider] == nil {
			values[provider] = make(map[string]*ProviderStats)
		}
		if values[provider][operation] == nil {
			values[provider][operation] = &ProviderStats{}
		}
		return values[provider][operation]
	}
	for key, count := range r.providerRequests {
		stats := get(key.provider, key.operation)
		stats.Requests += count
		switch key.outcome {
		case ProviderOutcomeError:
			stats.Errors += count
		case ProviderOutcomeBusiness:
			stats.BusinessErrors += count
		}
	}
	for key, sum := range r.providerDurationSum {
		stats := get(key.provider, key.operation)
		stats.DurationSum = sum
		stats.DurationCount = r.providerDurationCount[key]
	}
	for key, samples := range r.providerDurations {
		stats := get(key.provider, key.operation)
		stats.DurationP50Seconds = durationPercentile(samples, 0.50)
		stats.DurationP95Seconds = durationPercentile(samples, 0.95)
	}
	for provider, operations := range values {
		result[provider] = make(map[string]ProviderStats, len(operations))
		for operation, stats := range operations {
			result[provider][operation] = *stats
		}
	}
	return result
}

// durationPercentile returns the nearest-rank percentile of samples in
// seconds, or 0 when no samples were collected.
func durationPercentile(samples []float64, percentile float64) float64 {
	n := len(samples)
	if n == 0 {
		return 0
	}
	sorted := make([]float64, n)
	copy(sorted, samples)
	sort.Float64s(sorted)
	index := int(math.Ceil(percentile*float64(n))) - 1
	if index < 0 {
		index = 0
	}
	if index >= n {
		index = n - 1
	}
	return sorted[index]
}

// Render returns metrics in Prometheus text exposition format.
func (r *Registry) Render(trackingRecords int, providers []string) string {
	if r == nil {
		return ""
	}
	r.mu.Lock()
	requests := make([]struct {
		key   httpKey
		count uint64
	}, 0, len(r.requests))
	for key, count := range r.requests {
		requests = append(requests, struct {
			key   httpKey
			count uint64
		}{key: key, count: count})
	}
	routes := make([]struct {
		key   routeKey
		sum   float64
		count uint64
	}, 0, len(r.durationCount))
	for key, count := range r.durationCount {
		routes = append(routes, struct {
			key   routeKey
			sum   float64
			count uint64
		}{key: key, sum: r.durationSum[key], count: count})
	}
	providerRequests := make([]struct {
		key   providerKey
		count uint64
	}, 0, len(r.providerRequests))
	for key, count := range r.providerRequests {
		providerRequests = append(providerRequests, struct {
			key   providerKey
			count uint64
		}{key: key, count: count})
	}
	providerRoutes := make([]struct {
		key   providerOpKey
		sum   float64
		count uint64
	}, 0, len(r.providerDurationCount))
	for key, count := range r.providerDurationCount {
		providerRoutes = append(providerRoutes, struct {
			key   providerOpKey
			sum   float64
			count uint64
		}{key: key, sum: r.providerDurationSum[key], count: count})
	}
	rateLimited := r.rateLimited
	uptime := r.now().Sub(r.start).Seconds()
	r.mu.Unlock()

	sort.Slice(requests, func(i, j int) bool {
		a, b := requests[i].key, requests[j].key
		if a.path != b.path {
			return a.path < b.path
		}
		if a.method != b.method {
			return a.method < b.method
		}
		return a.status < b.status
	})
	sort.Slice(routes, func(i, j int) bool {
		a, b := routes[i].key, routes[j].key
		if a.path != b.path {
			return a.path < b.path
		}
		return a.method < b.method
	})
	sort.Slice(providerRequests, func(i, j int) bool {
		a, b := providerRequests[i].key, providerRequests[j].key
		if a.provider != b.provider {
			return a.provider < b.provider
		}
		if a.operation != b.operation {
			return a.operation < b.operation
		}
		return a.outcome < b.outcome
	})
	sort.Slice(providerRoutes, func(i, j int) bool {
		a, b := providerRoutes[i].key, providerRoutes[j].key
		if a.provider != b.provider {
			return a.provider < b.provider
		}
		return a.operation < b.operation
	})

	var b strings.Builder
	fmt.Fprintf(&b, "# HELP swap_uptime_seconds Process uptime in seconds.\n# TYPE swap_uptime_seconds gauge\nswap_uptime_seconds %.3f\n", uptime)
	b.WriteString("# HELP swap_http_requests_total Total HTTP requests processed by method, path and status.\n# TYPE swap_http_requests_total counter\n")
	for _, item := range requests {
		fmt.Fprintf(&b, "swap_http_requests_total{method=%s,path=%s,status=%s} %d\n",
			labelValue(item.key.method), labelValue(item.key.path), labelValue(fmt.Sprintf("%d", item.key.status)), item.count)
	}
	b.WriteString("# HELP swap_http_request_duration_seconds HTTP request duration summary.\n# TYPE swap_http_request_duration_seconds summary\n")
	for _, item := range routes {
		labels := fmt.Sprintf("method=%s,path=%s", labelValue(item.key.method), labelValue(item.key.path))
		fmt.Fprintf(&b, "swap_http_request_duration_seconds_sum{%s} %.6f\n", labels, item.sum)
		fmt.Fprintf(&b, "swap_http_request_duration_seconds_count{%s} %d\n", labels, item.count)
	}
	fmt.Fprintf(&b, "# HELP swap_rate_limited_requests_total Requests rejected by rate limiting.\n# TYPE swap_rate_limited_requests_total counter\nswap_rate_limited_requests_total %d\n", rateLimited)
	fmt.Fprintf(&b, "# HELP swap_tracking_records Number of stored swap tracking records.\n# TYPE swap_tracking_records gauge\nswap_tracking_records %d\n", trackingRecords)

	sortedProviders := append([]string(nil), providers...)
	sort.Strings(sortedProviders)
	b.WriteString("# HELP swap_crosschain_provider_info Configured cross-chain providers.\n# TYPE swap_crosschain_provider_info gauge\n")
	for _, provider := range sortedProviders {
		fmt.Fprintf(&b, "swap_crosschain_provider_info{provider=%s} 1\n", labelValue(provider))
	}
	b.WriteString("# HELP swap_provider_requests_total Provider requests by provider, operation and outcome.\n# TYPE swap_provider_requests_total counter\n")
	for _, item := range providerRequests {
		fmt.Fprintf(&b, "swap_provider_requests_total{provider=%s,operation=%s,outcome=%s} %d\n",
			labelValue(item.key.provider), labelValue(item.key.operation), labelValue(item.key.outcome), item.count)
	}
	b.WriteString("# HELP swap_provider_request_duration_seconds Provider request duration summary.\n# TYPE swap_provider_request_duration_seconds summary\n")
	for _, item := range providerRoutes {
		labels := fmt.Sprintf("provider=%s,operation=%s", labelValue(item.key.provider), labelValue(item.key.operation))
		fmt.Fprintf(&b, "swap_provider_request_duration_seconds_sum{%s} %.6f\n", labels, item.sum)
		fmt.Fprintf(&b, "swap_provider_request_duration_seconds_count{%s} %d\n", labels, item.count)
	}
	return b.String()
}

func labelValue(value string) string {
	replacer := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "\n", "\\n")
	return `"` + replacer.Replace(value) + `"`
}
