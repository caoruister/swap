// Package directswap implements direct-transfer swap orders: the user sends
// funds to a third-party provider's temporary deposit address and the provider
// forwards the converted asset to the recipient. Direct transfer orders are
// custodial while in progress and non-atomic.
package directswap

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// QuoteRequest is the resolved request sent to a direct-transfer provider.
type QuoteRequest struct {
	FromChainID string
	ToChainID   string
	FromToken   string
	ToToken     string
	FromSymbol  string
	ToSymbol    string
	FromNetwork string
	ToNetwork   string
	Amount      string
	Recipient   string
	RefundTo    string
}

// ProviderQuote is one provider's direct-transfer estimate.
type ProviderQuote struct {
	QuoteID      string
	AmountIn     string
	AmountOut    string
	AmountOutUSD string
	Rate         string
	MinAmount    string
	MaxAmount    string
	ETA          int
	ExpiresAt    *time.Time
	Fixed        bool
	QuoteOnly    bool
	KycRating    string
	KycRequired  *bool
	RefundPolicy string
	TermsURL     string
	Warnings     []string
}

// ProviderOrderRequest asks a provider to create a deposit-address order.
type ProviderOrderRequest struct {
	QuoteID     string
	FromChainID string
	ToChainID   string
	FromToken   string
	ToToken     string
	FromSymbol  string
	ToSymbol    string
	FromNetwork string
	ToNetwork   string
	Amount      string
	Recipient   string
	RefundTo    string
}

// ProviderOrder is a provider-created direct-transfer order or status update.
type ProviderOrder struct {
	ProviderOrderID     string     `json:"provider_order_id"`
	Status              string     `json:"status"`
	DepositAddress      string     `json:"deposit_address"`
	DepositMemo         string     `json:"deposit_memo"`
	DepositMemoRequired bool       `json:"deposit_memo_required"`
	AmountIn            string     `json:"amount_in"`
	AmountOut           string     `json:"amount_out"`
	AmountOutUSD        string     `json:"amount_out_usd"`
	Rate                string     `json:"rate"`
	ETA                 int        `json:"eta_seconds"`
	ExpiresAt           *time.Time `json:"expires_at,omitempty"`
	KycRating           string     `json:"kyc_rating"`
	KycRequired         *bool      `json:"kyc_required,omitempty"`
	RefundPolicy        string     `json:"refund_policy"`
	TermsURL            string     `json:"terms_url"`
	PayoutTXHash        string     `json:"payout_tx_hash"`
	RefundTXHash        string     `json:"refund_tx_hash"`
	FailureReason       string     `json:"failure_reason"`
	Warnings            []string   `json:"warnings,omitempty"`
}

type userIPContextKey struct{}

// WithUserIP attaches the end-user IP to a request context for providers that
// require forwarding it upstream (for example SideShift's x-user-ip header).
func WithUserIP(ctx context.Context, ip string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, userIPContextKey{}, strings.TrimSpace(ip))
}

func userIPFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	ip, _ := ctx.Value(userIPContextKey{}).(string)
	return strings.TrimSpace(ip)
}

// reservedUserIPPrefixes are address ranges that never belong to an end user.
// SideShift answers HTTP 400 when x-user-ip is loopback, private or otherwise
// reserved (for example when internal callers hit the API over localhost), so
// those addresses are omitted instead of forwarded.
var reservedUserIPPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("100::/64"),
	netip.MustParsePrefix("2001:db8::/32"),
}

// publicEndUserIP returns the normalized address when raw is a public,
// routable end-user IP, or "" when it is missing, invalid, private, loopback,
// link-local, multicast or reserved.
func publicEndUserIP(raw string) string {
	addr, err := netip.ParseAddr(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	addr = addr.Unmap()
	if !addr.IsGlobalUnicast() || addr.IsPrivate() || addr.IsLoopback() || addr.IsLinkLocalUnicast() {
		return ""
	}
	for _, prefix := range reservedUserIPPrefixes {
		if prefix.Contains(addr) {
			return ""
		}
	}
	return addr.String()
}

// businessError marks a request-level rejection (unsupported asset, amount
// outside provider limits, missing parameter) that says nothing about provider
// availability.
type businessError struct{ err error }

func (e *businessError) Error() string { return e.err.Error() }

func (e *businessError) Unwrap() error { return e.err }

func (e *businessError) Business() bool { return true }

func businessErrorf(format string, args ...any) error {
	return &businessError{err: fmt.Errorf(format, args...)}
}

// businessMarker is implemented by provider errors that classify themselves.
type businessMarker interface{ Business() bool }

// isBusinessStatusCode reports whether a provider HTTP response rejects the
// request parameters (bad request / unprocessable entity) rather than failing
// availability. Auth, rate-limit, timeouts and 5xx stay availability errors.
func isBusinessStatusCode(status int) bool {
	return status == http.StatusBadRequest || status == http.StatusUnprocessableEntity
}

// businessErrorHints are lowercase fragments of provider error codes and
// messages that signal a request-level rejection even when the provider
// reports it with a non-4xx status. SideShift answers HTTP 500 with code
// QUOTE_UNAVAILABLE when an amount is below the pair minimum.
var businessErrorHints = []string{
	"amount too low", "amount is too low", "amount is below", "below the minimum",
	"below min", "minimum deposit", "minimum amount", "min amount", "deposit minimum",
	"amount too small", "amount is too small", "amount too big", "amount is too big",
	"amount too large", "amount is too large", "amount too high", "amount is too high",
	"amount is above", "above the maximum", "above max", "exceeds the maximum",
	"exceeds maximum", "maximum amount", "max amount",
	"invalid amount", "amount is invalid", "amount must be",
	"pair is not available", "pair not available", "unsupported pair", "pair is not supported",
	"does not support", "is not supported", "invalid address", "address is invalid",
}

// isBusinessErrorDetail reports whether a provider error code or message
// describes a rejected request instead of an availability failure.
func isBusinessErrorDetail(code, message string) bool {
	text := strings.ToLower(strings.TrimSpace(code) + " " + strings.TrimSpace(message))
	for _, hint := range businessErrorHints {
		if strings.Contains(text, hint) {
			return true
		}
	}
	return false
}

// IsBusinessError reports whether err is a request-level rejection from a
// direct provider (amount below the minimum, unsupported pair, invalid
// request). Availability metrics exclude these from error rates.
func IsBusinessError(err error) bool {
	if err == nil {
		return false
	}
	var marker businessMarker
	if errors.As(err, &marker) {
		return marker.Business()
	}
	return false
}

// Provider is a direct-transfer exchange provider with a deposit address flow.
type Provider interface {
	// Name returns the stable provider identifier.
	Name() string
	// Quote returns an estimate for a direct transfer.
	Quote(ctx context.Context, req QuoteRequest) (ProviderQuote, error)
	// CreateOrder creates a deposit-address order.
	CreateOrder(ctx context.Context, req ProviderOrderRequest) (ProviderOrder, error)
	// OrderStatus refreshes the provider-side status of an order.
	OrderStatus(ctx context.Context, providerOrderID string) (ProviderOrder, error)
}

// Registry holds configured direct-transfer providers in registration order.
type Registry struct {
	mu        sync.RWMutex
	providers map[string]Provider
	order     []string
}

// NewRegistry creates a provider registry.
func NewRegistry(providers ...Provider) *Registry {
	r := &Registry{providers: map[string]Provider{}}
	for _, provider := range providers {
		r.Add(provider)
	}
	return r
}

// Add registers or replaces a provider by lowercase name.
func (r *Registry) Add(provider Provider) {
	if r == nil || provider == nil {
		return
	}
	name := strings.ToLower(strings.TrimSpace(provider.Name()))
	if name == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.providers == nil {
		r.providers = map[string]Provider{}
	}
	if _, exists := r.providers[name]; !exists {
		r.order = append(r.order, name)
	}
	r.providers[name] = provider
}

// Get returns a provider by name.
func (r *Registry) Get(name string) (Provider, bool) {
	if r == nil {
		return nil, false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	provider, ok := r.providers[strings.ToLower(strings.TrimSpace(name))]
	return provider, ok
}

// List returns providers in registration order.
func (r *Registry) List() []Provider {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Provider, 0, len(r.order))
	for _, name := range r.order {
		if provider, ok := r.providers[name]; ok {
			out = append(out, provider)
		}
	}
	return out
}

// Names returns configured provider names in registration order.
func (r *Registry) Names() []string {
	if r == nil {
		return []string{}
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, len(r.order))
	copy(out, r.order)
	return out
}

// HasProviders reports whether at least one provider is registered.
func (r *Registry) HasProviders() bool {
	if r == nil {
		return false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.order) > 0
}
