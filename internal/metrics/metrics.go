// Package metrics collects lightweight Prometheus-style process metrics.
package metrics

import (
	"fmt"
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

// Registry stores counters and duration summaries.
type Registry struct {
	mu            sync.Mutex
	start         time.Time
	now           func() time.Time
	requests      map[httpKey]uint64
	durationSum   map[routeKey]float64
	durationCount map[routeKey]uint64
	rateLimited   uint64
}

// New returns an empty registry.
func New() *Registry {
	now := time.Now
	return &Registry{
		start:         now(),
		now:           now,
		requests:      make(map[httpKey]uint64),
		durationSum:   make(map[routeKey]float64),
		durationCount: make(map[routeKey]uint64),
	}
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
	return b.String()
}

func labelValue(value string) string {
	replacer := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "\n", "\\n")
	return `"` + replacer.Replace(value) + `"`
}
