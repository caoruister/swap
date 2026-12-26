package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/directswap"
	"github.com/lfaoro/swap/internal/funnel"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/quotehistory"
)

const funnelDefaultWindow = "7d"

var funnelStore *funnel.Store

func newFunnelStoreFromEnv() *funnel.Store {
	opts := funnel.Options{
		Path: strings.TrimSpace(os.Getenv("SWAP_FUNNEL_FILE")),
		Max:  funnel.DefaultMaxEvents,
		TTL:  funnel.DefaultRetention,
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_FUNNEL_MAX")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			opts.Max = v
		}
	}
	if raw := strings.TrimSpace(os.Getenv("SWAP_FUNNEL_TTL_HOURS")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			opts.TTL = time.Duration(v) * time.Hour
		}
	}
	store, err := funnel.NewStore(opts)
	if err != nil {
		log.Printf("funnel store %q unavailable (%v); using in-memory store", opts.Path, err)
		opts.Path = ""
		store, _ = funnel.NewStore(opts)
	}
	if opts.Path != "" {
		log.Printf("funnel event store: %s (max=%d)", opts.Path, opts.Max)
	} else {
		log.Printf("funnel event store: in-memory (max=%d)", opts.Max)
	}
	return store
}

func recordFunnelEvent(stage, source string) {
	if funnelStore == nil {
		return
	}
	if err := funnelStore.Record(stage, source); err != nil {
		log.Printf("funnel event %s/%s: %v", stage, source, err)
	}
}

// funnelStage is one conversion step. Wallet and direct flows use different
// server-observable actions for each step but share the same stage row.
type funnelStage struct {
	Stage             string `json:"stage"`
	Label             string `json:"label"`
	Wallet            int    `json:"wallet"`
	Direct            int    `json:"direct"`
	Total             int    `json:"total"`
	ConversionPercent string `json:"conversion_percent,omitempty"`
}

// funnelWalletOutcomes breaks down tracked wallet swaps created in the window.
type funnelWalletOutcomes struct {
	Tracked int `json:"tracked"`
	Pending int `json:"pending"`
	Done    int `json:"done"`
	Failed  int `json:"failed"`
}

// funnelDirectOutcomes breaks down deposit-address orders created in the
// window, distinguishing unpaid, expired-unpaid, paid-in-progress and settled
// orders.
type funnelDirectOutcomes struct {
	Orders          int `json:"orders"`
	AwaitingDeposit int `json:"awaiting_deposit"`
	ExpiredUnpaid   int `json:"expired_unpaid"`
	PaidInProgress  int `json:"paid_in_progress"`
	Completed       int `json:"completed"`
	Failed          int `json:"failed"`
	Refunded        int `json:"refunded"`
}

type funnelResponse struct {
	GeneratedAt time.Time            `json:"generated_at"`
	Window      string               `json:"window"`
	Since       *time.Time           `json:"since,omitempty"`
	Stages      []funnelStage        `json:"stages"`
	Wallet      funnelWalletOutcomes `json:"wallet"`
	Direct      funnelDirectOutcomes `json:"direct"`
	Warnings    []string             `json:"warnings,omitempty"`
}

func parseFunnelWindow(raw string, now time.Time) (string, time.Time, error) {
	label := strings.ToLower(strings.TrimSpace(raw))
	if label == "" {
		label = funnelDefaultWindow
	}
	if label == "all" {
		return label, time.Time{}, nil
	}
	var window time.Duration
	switch label {
	case "24h":
		window = 24 * time.Hour
	case "7d":
		window = 7 * 24 * time.Hour
	case "30d":
		window = 30 * 24 * time.Hour
	default:
		return "", time.Time{}, fmt.Errorf("unsupported window %q; use 24h, 7d, 30d or all", raw)
	}
	return label, now.Add(-window), nil
}

func conversionPercent(current, previous int) string {
	if previous <= 0 {
		return ""
	}
	pct := (float64(current) / float64(previous)) * 100
	return strconv.FormatFloat(pct, 'f', 2, 64)
}

func buildFunnelResponse(now time.Time, label string, since time.Time) funnelResponse {
	walletQuotes := 0
	directQuotes := 0
	if quoteHistoryStore != nil {
		walletQuotes = quoteHistoryStore.Count(quotehistory.Filter{Source: quotehistory.SourceWallet, Since: since})
		directQuotes = quoteHistoryStore.Count(quotehistory.Filter{Source: quotehistory.SourceDirect, Since: since})
	}

	walletBuilds := 0
	walletIntents := 0
	directIntents := 0
	if funnelStore != nil {
		walletBuilds = funnelStore.Count(funnel.StageBuild, funnel.SourceWallet, since)
		walletIntents = funnelStore.Count(funnel.StageIntent, funnel.SourceWallet, since)
		directIntents = funnelStore.Count(funnel.StageIntent, funnel.SourceDirect, since)
	}

	walletOutcomes := funnelWalletOutcomes{}
	if trackingService != nil {
		for _, rec := range trackingService.All() {
			if !since.IsZero() && rec.CreatedAt.Before(since) {
				continue
			}
			walletOutcomes.Tracked++
			switch rec.Status {
			case models.SwapStatusDone:
				walletOutcomes.Done++
			case models.SwapStatusFailed:
				walletOutcomes.Failed++
			default:
				walletOutcomes.Pending++
			}
		}
	}

	directOutcomes := funnelDirectOutcomes{}
	if directOrderStore != nil {
		for _, order := range directOrderStore.All() {
			if !since.IsZero() && order.CreatedAt.Before(since) {
				continue
			}
			directOutcomes.Orders++
			switch order.Status {
			case directswap.StatusAwaitingDeposit:
				directOutcomes.AwaitingDeposit++
			case directswap.StatusExpired:
				directOutcomes.ExpiredUnpaid++
			case directswap.StatusConfirming, directswap.StatusProcessing, directswap.StatusSending:
				directOutcomes.PaidInProgress++
			case directswap.StatusCompleted:
				directOutcomes.Completed++
			case directswap.StatusFailed:
				directOutcomes.Failed++
			case directswap.StatusRefunded:
				directOutcomes.Refunded++
			default:
				directOutcomes.AwaitingDeposit++
			}
		}
	}
	directDepositsSeen := directOutcomes.Orders - directOutcomes.AwaitingDeposit - directOutcomes.ExpiredUnpaid

	stages := []funnelStage{
		{Stage: "quotes", Label: "Quote responses", Wallet: walletQuotes, Direct: directQuotes},
		{Stage: "intent", Label: "Wallet connect clicked / direct flow opened", Wallet: walletIntents, Direct: directIntents},
		{Stage: "selected", Label: "Route selected / order created", Wallet: walletBuilds, Direct: directOutcomes.Orders},
		{Stage: "submitted", Label: "Signed or deposit seen", Wallet: walletOutcomes.Tracked, Direct: directDepositsSeen},
		{Stage: "settled", Label: "Settled", Wallet: walletOutcomes.Done, Direct: directOutcomes.Completed},
	}
	// Conversion is measured against the previous stage, falling back to the
	// nearest earlier stage with data so a stage without events yet (for
	// example client intent before any event is recorded) does not blank out
	// the stages after it.
	previous := 0
	lastNonZero := 0
	for i := range stages {
		stages[i].Total = stages[i].Wallet + stages[i].Direct
		if i > 0 {
			base := previous
			if base == 0 {
				base = lastNonZero
			}
			stages[i].ConversionPercent = conversionPercent(stages[i].Total, base)
		}
		if stages[i].Total > 0 {
			lastNonZero = stages[i].Total
		}
		previous = stages[i].Total
	}

	resp := funnelResponse{
		GeneratedAt: now,
		Window:      label,
		Stages:      stages,
		Wallet:      walletOutcomes,
		Direct:      directOutcomes,
	}
	if !since.IsZero() {
		sinceUTC := since.UTC()
		resp.Since = &sinceUTC
	}
	if quoteHistoryStore == nil || funnelStore == nil {
		resp.Warnings = append(resp.Warnings, "some funnel stores are not configured; counts may be partial")
	}
	return resp
}

func funnelHandler(w http.ResponseWriter, r *http.Request) {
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
	label, since, err := parseFunnelWindow(r.URL.Query().Get("window"), now)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, buildFunnelResponse(now, label, since))
}
