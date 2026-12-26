package main

import (
	"fmt"
	"math/big"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/directswap"
	"github.com/lfaoro/swap/internal/models"
)

const revenueDefaultWindow = "30d"

// revenueProviderRow summarizes wallet-signed swaps and the platform fee
// recorded on them for one provider.
type revenueProviderRow struct {
	Provider           string `json:"provider"`
	Tracked            int    `json:"tracked"`
	Completed          int    `json:"completed"`
	Pending            int    `json:"pending"`
	Failed             int    `json:"failed"`
	TrackedVolumeUSD   string `json:"tracked_volume_usd"`
	CompletedVolumeUSD string `json:"completed_volume_usd"`
	CompletedFeeUSD    string `json:"completed_fee_usd"`
	PendingFeeUSD      string `json:"pending_fee_usd"`
	Unpriced           int    `json:"unpriced"`
}

// revenueDirectRow summarizes deposit-address orders, which earn affiliate
// commission at the provider rather than an on-chain platform fee.
type revenueDirectRow struct {
	Provider            string `json:"provider"`
	Orders              int    `json:"orders"`
	Completed           int    `json:"completed"`
	ExpiredUnpaid       int    `json:"expired_unpaid"`
	PaidInProgress      int    `json:"paid_in_progress"`
	CompletedVolumeUSD  string `json:"completed_volume_usd"`
	AffiliateConfigured bool   `json:"affiliate_configured"`
}

// revenueAPIUsage reports API key consumption that a paid plan could bill on.
type revenueAPIUsage struct {
	Keys     int    `json:"keys"`
	Requests uint64 `json:"requests"`
	Errors   uint64 `json:"errors"`
	Quotes   uint64 `json:"quotes"`
	Builds   uint64 `json:"builds"`
}

// revenueFeeConfig documents the pricing currently applied per provider so the
// operator can check recorded fees against the configured rates.
type revenueFeeConfig struct {
	Provider           string  `json:"provider"`
	FeePercent         float64 `json:"fee_percent"`
	FeeSide            string  `json:"fee_side,omitempty"`
	ReferrerConfigured bool    `json:"referrer_configured"`
}

type revenueTotals struct {
	TrackedSwaps             int    `json:"tracked_swaps"`
	CompletedSwaps           int    `json:"completed_swaps"`
	UnpricedSwaps            int    `json:"unpriced_swaps"`
	CompletedVolumeUSD       string `json:"completed_volume_usd"`
	CompletedFeeUSD          string `json:"completed_fee_usd"`
	PendingFeeUSD            string `json:"pending_fee_usd"`
	DirectCompletedOrders    int    `json:"direct_completed_orders"`
	DirectCompletedVolumeUSD string `json:"direct_completed_volume_usd"`
}

type revenueResponse struct {
	GeneratedAt time.Time            `json:"generated_at"`
	Window      string               `json:"window"`
	Since       *time.Time           `json:"since,omitempty"`
	Wallet      []revenueProviderRow `json:"wallet"`
	Direct      []revenueDirectRow   `json:"direct"`
	API         revenueAPIUsage      `json:"api"`
	FeeConfig   []revenueFeeConfig   `json:"fee_config"`
	Totals      revenueTotals        `json:"totals"`
	Warnings    []string             `json:"warnings,omitempty"`
}

// revenueAccumulator collects decimal sums while rows are built, because
// dollar amounts are strings and must be added exactly.
type revenueAccumulator struct {
	row             revenueProviderRow
	trackedVolume   *big.Rat
	completedVolume *big.Rat
	completedFee    *big.Rat
	pendingFee      *big.Rat
}

func newRevenueAccumulator(provider string) *revenueAccumulator {
	return &revenueAccumulator{
		row:             revenueProviderRow{Provider: provider},
		trackedVolume:   new(big.Rat),
		completedVolume: new(big.Rat),
		completedFee:    new(big.Rat),
		pendingFee:      new(big.Rat),
	}
}

// addDecimal accumulates value into sum and reports whether it parsed.
func addDecimal(sum *big.Rat, value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	parsed, ok := new(big.Rat).SetString(value)
	if !ok {
		return false
	}
	sum.Add(sum, parsed)
	return true
}

// formatDecimal renders USD sums: dollar amounts use two decimals, and values
// below one dollar keep up to six digits so tiny fees stay visible.
func formatDecimal(value *big.Rat) string {
	if value == nil {
		return "0.00"
	}
	if new(big.Rat).Abs(value).Cmp(big.NewRat(1, 1)) >= 0 {
		return value.FloatString(2)
	}
	rendered := value.FloatString(6)
	dot := strings.IndexByte(rendered, '.')
	if dot < 0 {
		return rendered + ".00"
	}
	frac := strings.TrimRight(rendered[dot+1:], "0")
	for len(frac) < 2 {
		frac += "0"
	}
	return rendered[:dot] + "." + frac
}

// buildRevenueResponse aggregates tracked wallet swaps, direct orders and API
// usage for the requested window. Fees come from the quote that built each
// tracked swap, so the report reflects what SwapMesh charged instead of an
// estimate from current rates.
func buildRevenueResponse(now time.Time, label string, since time.Time) revenueResponse {
	inWindow := func(created time.Time) bool {
		return since.IsZero() || !created.Before(since)
	}

	wallet := map[string]*revenueAccumulator{}
	completedVolume := new(big.Rat)
	completedFee := new(big.Rat)
	pendingFee := new(big.Rat)
	totals := revenueTotals{}

	if trackingService != nil {
		for _, rec := range trackingService.All() {
			if !inWindow(rec.CreatedAt) {
				continue
			}
			provider := strings.ToLower(strings.TrimSpace(rec.Provider))
			if provider == "" {
				provider = "unknown"
			}
			acc, ok := wallet[provider]
			if !ok {
				acc = newRevenueAccumulator(provider)
				wallet[provider] = acc
			}
			acc.row.Tracked++
			totals.TrackedSwaps++

			status := strings.ToLower(strings.TrimSpace(rec.Status))
			completed := status == models.SwapStatusDone
			failed := status == models.SwapStatusFailed
			switch {
			case completed:
				acc.row.Completed++
				totals.CompletedSwaps++
			case failed:
				acc.row.Failed++
			default:
				acc.row.Pending++
			}

			volumeRecorded := addDecimal(acc.trackedVolume, rec.AmountInUSD)
			if volumeRecorded && completed {
				addDecimal(acc.completedVolume, rec.AmountInUSD)
				addDecimal(completedVolume, rec.AmountInUSD)
			}
			feeRecorded := addDecimal(new(big.Rat), rec.PlatformFeeUSD)
			switch {
			case feeRecorded && completed:
				addDecimal(acc.completedFee, rec.PlatformFeeUSD)
				addDecimal(completedFee, rec.PlatformFeeUSD)
			case feeRecorded && !failed:
				addDecimal(acc.pendingFee, rec.PlatformFeeUSD)
				addDecimal(pendingFee, rec.PlatformFeeUSD)
			}
			if !volumeRecorded && !feeRecorded {
				acc.row.Unpriced++
				totals.UnpricedSwaps++
			}
		}
	}

	walletProviders := make([]string, 0, len(wallet))
	for provider := range wallet {
		walletProviders = append(walletProviders, provider)
	}
	sort.Strings(walletProviders)
	walletRows := make([]revenueProviderRow, 0, len(walletProviders))
	for _, provider := range walletProviders {
		acc := wallet[provider]
		acc.row.TrackedVolumeUSD = formatDecimal(acc.trackedVolume)
		acc.row.CompletedVolumeUSD = formatDecimal(acc.completedVolume)
		acc.row.CompletedFeeUSD = formatDecimal(acc.completedFee)
		acc.row.PendingFeeUSD = formatDecimal(acc.pendingFee)
		walletRows = append(walletRows, acc.row)
	}

	direct := map[string]*revenueDirectRow{}
	directProviderVolume := map[string]*big.Rat{}
	directVolume := new(big.Rat)
	if directOrderStore != nil {
		for _, order := range directOrderStore.All() {
			if !inWindow(order.CreatedAt) {
				continue
			}
			provider := strings.ToLower(strings.TrimSpace(order.Provider))
			if provider == "" {
				provider = "unknown"
			}
			row, ok := direct[provider]
			if !ok {
				row = &revenueDirectRow{Provider: provider}
				direct[provider] = row
			}
			row.Orders++
			switch order.Status {
			case directswap.StatusCompleted:
				row.Completed++
				totals.DirectCompletedOrders++
				usd := strings.TrimSpace(order.AmountOutUSD)
				if usd == "" {
					// Direct providers report no USD value; value the order with
					// the recorded route price for the same pair.
					usd = estimateAmountOutUSD(
						order.FromChainID,
						order.ToChainID,
						order.FromToken.Symbol,
						order.ToToken.Symbol,
						order.AmountOut,
					)
				}
				sum, ok := directProviderVolume[provider]
				if !ok {
					sum = new(big.Rat)
					directProviderVolume[provider] = sum
				}
				if addDecimal(sum, usd) {
					addDecimal(directVolume, usd)
				}
			case directswap.StatusExpired:
				row.ExpiredUnpaid++
			case directswap.StatusConfirming, directswap.StatusProcessing, directswap.StatusSending:
				row.PaidInProgress++
			}
		}
	}

	directProviders := make([]string, 0, len(direct))
	for provider := range direct {
		directProviders = append(directProviders, provider)
	}
	sort.Strings(directProviders)
	directRows := make([]revenueDirectRow, 0, len(directProviders))
	for _, provider := range directProviders {
		row := direct[provider]
		row.CompletedVolumeUSD = formatDecimal(directProviderVolume[provider])
		row.AffiliateConfigured = directAffiliateConfigured(provider)
		directRows = append(directRows, *row)
	}

	api := revenueAPIUsage{}
	if apiKeyRegistry != nil {
		api.Keys = apiKeyRegistry.Keys()
		for _, usage := range apiKeyRegistry.Usage() {
			api.Requests += usage.Requests
			api.Errors += usage.Errors
			api.Quotes += usage.Quotes
			api.Builds += usage.Builds
		}
	}

	totals.CompletedVolumeUSD = formatDecimal(completedVolume)
	totals.CompletedFeeUSD = formatDecimal(completedFee)
	totals.PendingFeeUSD = formatDecimal(pendingFee)
	totals.DirectCompletedVolumeUSD = formatDecimal(directVolume)

	resp := revenueResponse{
		GeneratedAt: now,
		Window:      label,
		Wallet:      walletRows,
		Direct:      directRows,
		API:         api,
		FeeConfig:   platformFeeConfig(),
		Totals:      totals,
	}
	if !since.IsZero() {
		sinceUTC := since.UTC()
		resp.Since = &sinceUTC
	}
	if trackingService == nil {
		resp.Warnings = append(resp.Warnings, "tracking service is not configured; wallet revenue is unavailable")
	}
	if directOrderStore == nil {
		resp.Warnings = append(resp.Warnings, "direct order store is not configured; direct volume is unavailable")
	}
	if totals.UnpricedSwaps > 0 {
		resp.Warnings = append(resp.Warnings, fmt.Sprintf(
			"%d tracked swaps have no recorded fee (built before fee capture or without a bound quote); their fee and volume are excluded",
			totals.UnpricedSwaps,
		))
	}
	return resp
}

// directAffiliateConfigured reports whether the direct provider is configured
// with credentials that attribute orders to SwapMesh at the provider.
func directAffiliateConfigured(provider string) bool {
	switch provider {
	case "sideshift":
		return strings.TrimSpace(os.Getenv("SWAP_SIDESHIFT_AFFILIATE_ID")) != ""
	case "changenow":
		return strings.TrimSpace(os.Getenv("SWAP_CHANGENOW_API_KEY")) != ""
	default:
		return false
	}
}

func envFloat(name string) float64 {
	value, err := strconv.ParseFloat(strings.TrimSpace(os.Getenv(name)), 64)
	if err != nil || value < 0 {
		return 0
	}
	return value
}

func envBpsAsPercent(name string) float64 {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return 0
	}
	bps, err := strconv.ParseFloat(raw, 64)
	if err != nil || bps < 0 {
		return 0
	}
	return bps / 100
}

// platformFeeConfig reports the fees enabled by environment configuration.
// A configured percentage only earns when its payout destination is present,
// which mirrors how the providers disable fees without a referrer.
func platformFeeConfig() []revenueFeeConfig {
	rows := []revenueFeeConfig{
		{
			Provider:           "lifi",
			FeePercent:         envFloat("SWAP_LIFI_FEE_PERCENT"),
			ReferrerConfigured: strings.TrimSpace(os.Getenv("SWAP_LIFI_INTEGRATOR")) != "",
		},
		{
			Provider:           "okx",
			FeePercent:         envFloat("SWAP_OKX_FEE_PERCENT"),
			FeeSide:            strings.ToLower(firstNonEmpty(strings.TrimSpace(os.Getenv("SWAP_OKX_FEE_SIDE")), "from")),
			ReferrerConfigured: strings.TrimSpace(os.Getenv("SWAP_OKX_REFERRER_ADDRESS")) != "",
		},
		{
			Provider:           "paraswap",
			FeePercent:         envBpsAsPercent("SWAP_PARASWAP_PARTNER_FEE_BPS"),
			ReferrerConfigured: strings.TrimSpace(os.Getenv("SWAP_PARASWAP_PARTNER_ADDRESS")) != "",
		},
		{
			Provider:           "jupiter",
			FeePercent:         envBpsAsPercent("SWAP_JUPITER_FEE_BPS"),
			ReferrerConfigured: strings.TrimSpace(os.Getenv("SWAP_JUPITER_FEE_ACCOUNT")) != "",
		},
		{
			Provider:           "bungee",
			FeePercent:         envBpsAsPercent("SWAP_BUNGEE_FEE_BPS"),
			ReferrerConfigured: strings.TrimSpace(os.Getenv("SWAP_BUNGEE_FEE_TAKER_ADDRESS")) != "",
		},
	}
	for i := range rows {
		if !rows[i].ReferrerConfigured {
			rows[i].FeePercent = 0
		}
	}
	return rows
}

func revenueHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if !adminAuthConfigured() {
		writeJSONError(w, http.StatusForbidden, "admin API is disabled; set SWAP_ADMIN_TOKEN")
		return
	}
	if !isAdminRequest(r) {
		writeJSONError(w, http.StatusUnauthorized, "valid X-Admin-Token required")
		return
	}
	now := time.Now().UTC()
	raw := strings.TrimSpace(r.URL.Query().Get("window"))
	if raw == "" {
		raw = revenueDefaultWindow
	}
	label, since, err := parseFunnelWindow(raw, now)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, buildRevenueResponse(now, label, since))
}
