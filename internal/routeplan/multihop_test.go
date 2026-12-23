package routeplan

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/routing"
	"github.com/lfaoro/swap/internal/tokens"
)

func multiHopInput(t *testing.T, fromChainID, toChainID, fromToken, toToken string) MultiHopInput {
	t.Helper()
	fromChain, ok := chains.ByID(fromChainID)
	if !ok {
		t.Fatalf("unknown from chain %q", fromChainID)
	}
	toChain, ok := chains.ByID(toChainID)
	if !ok {
		t.Fatalf("unknown to chain %q", toChainID)
	}
	from, ok := tokens.Find(fromChain.ID, fromToken)
	if !ok {
		t.Fatalf("unknown from token %q", fromToken)
	}
	to, ok := tokens.Find(toChain.ID, toToken)
	if !ok {
		t.Fatalf("unknown to token %q", toToken)
	}
	return MultiHopInput{
		Request: models.QuoteRequest{
			FromChainID: fromChain.ID,
			ToChainID:   toChain.ID,
			FromToken:   fromToken,
			ToToken:     toToken,
			Amount:      "1",
			Side:        models.SideExactIn,
		},
		FromChain: fromChain,
		ToChain:   toChain,
		FromToken: from,
		ToToken:   to,
	}
}

func resolveSymbol(t *testing.T, chainID, identifier string) string {
	t.Helper()
	token, ok := tokens.Find(chainID, identifier)
	if !ok {
		t.Fatalf("resolve %q on %s", identifier, chainID)
	}
	return token.Symbol
}

func TestPlanMultiHopAutoFindsBetterPath(t *testing.T) {
	input := multiHopInput(t, "eip155:1", "eip155:1", "ETH", "UNI")
	fetch := func(_ context.Context, req models.QuoteRequest) ([]models.Quote, []string, error) {
		from := resolveSymbol(t, req.FromChainID, req.FromToken)
		to := resolveSymbol(t, req.ToChainID, req.ToToken)
		switch {
		case from == "ETH" && to == "UNI":
			return []models.Quote{testQuote("d", "dex", "1", "100", "100", 120)}, []string{"direct notice"}, nil
		case from == "ETH" && to == "USDC":
			return []models.Quote{testQuote("h1", "dex", "1", "1000", "1000", 30)}, nil, nil
		case from == "USDC" && to == "UNI" && req.Amount == "1000":
			return []models.Quote{testQuote("h2", "dex", "1000", "110", "110", 40)}, nil, nil
		}
		return nil, nil, nil
	}

	plan, err := PlanMultiHop(context.Background(), input, MultiHopOptions{
		Strategy: routing.BestOutput,
		IDPrefix: "mh-RQ1",
	}, fetch)
	if err != nil {
		t.Fatalf("PlanMultiHop: %v", err)
	}
	if plan.Recommended != RecommendMultiHop {
		t.Fatalf("recommended = %q want %q (reason %q)", plan.Recommended, RecommendMultiHop, plan.Reason)
	}
	if plan.Atomic || plan.MaxHops != AutoMaxHops {
		t.Fatalf("plan meta = atomic:%v max_hops:%d", plan.Atomic, plan.MaxHops)
	}
	if plan.Direct == nil || plan.Direct.AmountOut != "100" || plan.Direct.QuoteID != "mh-RQ1-direct" {
		t.Fatalf("direct = %+v", plan.Direct)
	}
	if len(plan.Paths) != DefaultMaxCandidates {
		t.Fatalf("paths = %d want %d", len(plan.Paths), DefaultMaxCandidates)
	}
	if plan.BestPathIndex == nil || *plan.BestPathIndex != 0 {
		t.Fatalf("best path index = %v", plan.BestPathIndex)
	}
	best := plan.Paths[0]
	if !best.Feasible || best.AmountOut != "110" || best.TotalETASeconds != 70 {
		t.Fatalf("best path = %+v", best)
	}
	if len(best.Hops) != 2 {
		t.Fatalf("hops = %d want 2", len(best.Hops))
	}
	if best.Hops[0].QuoteID != "mh-RQ1-p0-h1" || best.Hops[1].QuoteID != "mh-RQ1-p0-h2" {
		t.Fatalf("hop ids = %q / %q", best.Hops[0].QuoteID, best.Hops[1].QuoteID)
	}
	if best.Hops[0].AmountOut != "1000" || best.Hops[1].AmountIn != "1000" {
		t.Fatalf("hop amount chaining = %+v / %+v", best.Hops[0], best.Hops[1])
	}
	if best.Hops[1].FromToken.Symbol != "USDC" || best.Hops[1].ToToken.Symbol != "UNI" {
		t.Fatalf("hop token refs = %+v", best.Hops[1])
	}
	if len(best.IntermediateTokens) != 1 || best.IntermediateTokens[0].Symbol != "USDC" {
		t.Fatalf("intermediates = %+v", best.IntermediateTokens)
	}
	if best.Risk.Level != "low" || !containsString(best.Risk.Flags, "multi_hop") || !containsString(best.Risk.Flags, "non_atomic") {
		t.Fatalf("path risk = %+v", best.Risk)
	}
	if plan.ImprovementAmountOut != "10" || plan.ImprovementPercent != "10" {
		t.Fatalf("improvement = %q / %q", plan.ImprovementAmountOut, plan.ImprovementPercent)
	}
	if !strings.Contains(plan.Reason, "USDC") {
		t.Fatalf("reason = %q", plan.Reason)
	}
	var sawNonAtomic, sawInfeasible bool
	for _, warning := range plan.Warnings {
		if strings.Contains(warning, "non-atomic") {
			sawNonAtomic = true
		}
		if strings.Contains(warning, "3 of 4 candidate multi-hop paths were not executable") {
			sawInfeasible = true
		}
	}
	if !sawNonAtomic || !sawInfeasible {
		t.Fatalf("warnings = %v", plan.Warnings)
	}
}

func TestPlanMultiHopExplicitViaUsesOrderedHops(t *testing.T) {
	input := multiHopInput(t, "eip155:1", "eip155:1", "ETH", "UNI")
	fetch := func(_ context.Context, req models.QuoteRequest) ([]models.Quote, []string, error) {
		from := resolveSymbol(t, req.FromChainID, req.FromToken)
		to := resolveSymbol(t, req.ToChainID, req.ToToken)
		switch {
		case from == "ETH" && to == "UNI":
			return []models.Quote{testQuote("d", "dex", "1", "100", "100", 120)}, nil, nil
		case from == "ETH" && to == "WBTC":
			return []models.Quote{testQuote("h1", "dex", "1", "0.015", "1000", 20)}, nil, nil
		case from == "WBTC" && to == "USDC" && req.Amount == "0.015":
			return []models.Quote{testQuote("h2", "dex", "0.015", "1000", "1000", 25)}, nil, nil
		case from == "USDC" && to == "UNI" && req.Amount == "1000":
			return []models.Quote{testQuote("h3", "dex", "1000", "120", "120", 35)}, nil, nil
		}
		return nil, nil, nil
	}

	plan, err := PlanMultiHop(context.Background(), input, MultiHopOptions{
		Via: []Hub{
			{ChainID: "eip155:1", Token: "WBTC"},
			{ChainID: "eip155:1", Token: "USDC"},
		},
		IDPrefix: "mh-RQ2",
	}, fetch)
	if err != nil {
		t.Fatalf("PlanMultiHop: %v", err)
	}
	if plan.MaxHops != 3 {
		t.Fatalf("max_hops = %d want 3", plan.MaxHops)
	}
	if len(plan.Paths) != 1 || !plan.Paths[0].Feasible {
		t.Fatalf("paths = %+v", plan.Paths)
	}
	path := plan.Paths[0]
	if len(path.Hops) != 3 {
		t.Fatalf("hops = %d want 3", len(path.Hops))
	}
	if path.Hops[0].ToToken.Symbol != "WBTC" || path.Hops[1].ToToken.Symbol != "USDC" || path.Hops[2].ToToken.Symbol != "UNI" {
		t.Fatalf("hop tokens = %+v", path.Hops)
	}
	if path.AmountOut != "120" || path.TotalETASeconds != 80 {
		t.Fatalf("path totals = %q / %d", path.AmountOut, path.TotalETASeconds)
	}
	if plan.Recommended != RecommendMultiHop || plan.ImprovementAmountOut != "20" {
		t.Fatalf("recommendation = %q improvement=%q", plan.Recommended, plan.ImprovementAmountOut)
	}
	if len(path.IntermediateTokens) != 2 || path.IntermediateTokens[0].Symbol != "WBTC" || path.IntermediateTokens[1].Symbol != "USDC" {
		t.Fatalf("intermediates = %+v", path.IntermediateTokens)
	}
}

func TestPlanMultiHopPrefersDirectWhenBetter(t *testing.T) {
	input := multiHopInput(t, "eip155:1", "eip155:1", "ETH", "UNI")
	fetch := func(_ context.Context, req models.QuoteRequest) ([]models.Quote, []string, error) {
		from := resolveSymbol(t, req.FromChainID, req.FromToken)
		to := resolveSymbol(t, req.ToChainID, req.ToToken)
		switch {
		case from == "ETH" && to == "UNI":
			return []models.Quote{testQuote("d", "dex", "1", "1000", "1000", 60)}, nil, nil
		case from == "ETH" && to == "USDC":
			return []models.Quote{testQuote("h1", "dex", "1", "900", "900", 30)}, nil, nil
		case from == "USDC" && to == "UNI":
			return []models.Quote{testQuote("h2", "dex", req.Amount, "950", "950", 30)}, nil, nil
		}
		return nil, nil, nil
	}
	plan, err := PlanMultiHop(context.Background(), input, MultiHopOptions{MaxCandidates: 1}, fetch)
	if err != nil {
		t.Fatalf("PlanMultiHop: %v", err)
	}
	if plan.Recommended != RecommendDirect {
		t.Fatalf("recommended = %q want direct (%q)", plan.Recommended, plan.Reason)
	}
	if plan.ImprovementAmountOut != "" || plan.ImprovementPercent != "" {
		t.Fatalf("improvement should be empty, got %q / %q", plan.ImprovementAmountOut, plan.ImprovementPercent)
	}
	if !strings.Contains(plan.Reason, "direct") {
		t.Fatalf("reason = %q", plan.Reason)
	}
}

func TestPlanMultiHopReportsFailedHop(t *testing.T) {
	input := multiHopInput(t, "eip155:1", "eip155:1", "ETH", "UNI")
	fetch := func(_ context.Context, req models.QuoteRequest) ([]models.Quote, []string, error) {
		from := resolveSymbol(t, req.FromChainID, req.FromToken)
		to := resolveSymbol(t, req.ToChainID, req.ToToken)
		switch {
		case from == "ETH" && to == "UNI":
			return []models.Quote{testQuote("d", "dex", "1", "100", "100", 60)}, nil, nil
		case from == "ETH" && to == "USDC":
			return []models.Quote{testQuote("h1", "dex", "1", "900", "900", 30)}, nil, nil
		case from == "USDC" && to == "UNI":
			return nil, nil, errors.New("provider down")
		}
		return nil, nil, nil
	}
	plan, err := PlanMultiHop(context.Background(), input, MultiHopOptions{MaxCandidates: 1}, fetch)
	if err != nil {
		t.Fatalf("PlanMultiHop: %v", err)
	}
	if len(plan.Paths) != 1 || plan.Paths[0].Feasible {
		t.Fatalf("paths = %+v", plan.Paths)
	}
	path := plan.Paths[0]
	if len(path.Hops) != 2 {
		t.Fatalf("hops = %d want 2", len(path.Hops))
	}
	if path.Hops[1].Error != "provider down" || !strings.Contains(path.Error, "hop 2 unavailable") {
		t.Fatalf("path error = %q hop error = %q", path.Error, path.Hops[1].Error)
	}
	if plan.BestPathIndex != nil {
		t.Fatalf("best path index should be nil, got %v", *plan.BestPathIndex)
	}
	if plan.Recommended != RecommendDirect {
		t.Fatalf("recommended = %q want direct", plan.Recommended)
	}
}

func TestPlanMultiHopStrategies(t *testing.T) {
	input := multiHopInput(t, "eip155:1", "eip155:1", "ETH", "UNI")

	t.Run("fastest", func(t *testing.T) {
		fetch := func(_ context.Context, req models.QuoteRequest) ([]models.Quote, []string, error) {
			from := resolveSymbol(t, req.FromChainID, req.FromToken)
			to := resolveSymbol(t, req.ToChainID, req.ToToken)
			switch {
			case from == "ETH" && to == "UNI":
				return []models.Quote{testQuote("d", "dex", "1", "1000", "1000", 600)}, nil, nil
			case from == "ETH" && to == "USDC":
				return []models.Quote{testQuote("h1", "dex", "1", "900", "900", 30)}, nil, nil
			case from == "USDC" && to == "UNI":
				return []models.Quote{testQuote("h2", "dex", req.Amount, "950", "950", 40)}, nil, nil
			}
			return nil, nil, nil
		}
		plan, err := PlanMultiHop(context.Background(), input, MultiHopOptions{
			MaxCandidates: 1,
			Strategy:      routing.Fastest,
		}, fetch)
		if err != nil {
			t.Fatalf("PlanMultiHop: %v", err)
		}
		if plan.Recommended != RecommendMultiHop {
			t.Fatalf("recommended = %q want multihop (%q)", plan.Recommended, plan.Reason)
		}
		if !strings.Contains(plan.Reason, "arrives in") {
			t.Fatalf("reason = %q", plan.Reason)
		}
	})

	t.Run("lowest risk", func(t *testing.T) {
		risky := testQuote("d", "dex", "1", "1000", "1000", 60)
		risky.Risk = models.RiskAssessment{Level: "high", Flags: []string{"high_price_impact"}}
		fetch := func(_ context.Context, req models.QuoteRequest) ([]models.Quote, []string, error) {
			from := resolveSymbol(t, req.FromChainID, req.FromToken)
			to := resolveSymbol(t, req.ToChainID, req.ToToken)
			switch {
			case from == "ETH" && to == "UNI":
				return []models.Quote{risky}, nil, nil
			case from == "ETH" && to == "USDC":
				return []models.Quote{testQuote("h1", "dex", "1", "900", "900", 30)}, nil, nil
			case from == "USDC" && to == "UNI":
				return []models.Quote{testQuote("h2", "dex", req.Amount, "950", "950", 40)}, nil, nil
			}
			return nil, nil, nil
		}
		plan, err := PlanMultiHop(context.Background(), input, MultiHopOptions{
			MaxCandidates: 1,
			Strategy:      routing.LowestRisk,
		}, fetch)
		if err != nil {
			t.Fatalf("PlanMultiHop: %v", err)
		}
		if plan.Recommended != RecommendMultiHop {
			t.Fatalf("recommended = %q want multihop (%q)", plan.Recommended, plan.Reason)
		}
		if plan.Paths[0].Risk.Level != "low" {
			t.Fatalf("path risk = %+v", plan.Paths[0].Risk)
		}
	})
}

func TestPlanMultiHopValidation(t *testing.T) {
	input := multiHopInput(t, "eip155:1", "eip155:1", "ETH", "UNI")
	noop := func(context.Context, models.QuoteRequest) ([]models.Quote, []string, error) {
		return nil, nil, nil
	}
	if _, err := PlanMultiHop(context.Background(), input, MultiHopOptions{}, nil); err == nil {
		t.Fatal("nil fetch should fail")
	}
	badAmount := input
	badAmount.Request.Amount = "abc"
	if _, err := PlanMultiHop(context.Background(), badAmount, MultiHopOptions{}, noop); err == nil {
		t.Fatal("bad amount should fail")
	}
	if _, err := PlanMultiHop(context.Background(), input, MultiHopOptions{MaxCandidates: MaxCandidatesLimit + 1}, noop); !errors.Is(err, ErrInvalidMaxCandidates) {
		t.Fatalf("max candidates error = %v", err)
	}
	if _, err := PlanMultiHop(context.Background(), input, MultiHopOptions{Via: []Hub{
		{ChainID: "ethereum", Token: "USDC"},
		{ChainID: "ethereum", Token: "USDT"},
		{ChainID: "ethereum", Token: "DAI"},
	}}, noop); !errors.Is(err, ErrTooManyHubs) {
		t.Fatalf("too many hubs error = %v", err)
	}
	cases := []struct {
		name string
		via  []Hub
	}{
		{name: "missing fields", via: []Hub{{ChainID: "", Token: "USDC"}}},
		{name: "unknown chain", via: []Hub{{ChainID: "unknown", Token: "USDC"}}},
		{name: "unknown token", via: []Hub{{ChainID: "ethereum", Token: "NOPE"}}},
		{name: "from token", via: []Hub{{ChainID: "ethereum", Token: "ETH"}}},
		{name: "to token", via: []Hub{{ChainID: "ethereum", Token: "UNI"}}},
		{name: "duplicate", via: []Hub{
			{ChainID: "ethereum", Token: "USDC"},
			{ChainID: "eip155:1", Token: "USDC"},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := PlanMultiHop(context.Background(), input, MultiHopOptions{Via: tc.via}, noop)
			if !errors.Is(err, ErrInvalidHub) {
				t.Fatalf("error = %v want ErrInvalidHub", err)
			}
		})
	}
}

func TestAutoHubCandidates(t *testing.T) {
	t.Run("same chain", func(t *testing.T) {
		input := multiHopInput(t, "eip155:1", "eip155:1", "ETH", "UNI")
		hubs := autoHubCandidates(input, 4)
		if len(hubs) == 0 || hubs[0].Symbol != "USDC" || hubs[0].ChainID != "eip155:1" {
			t.Fatalf("hubs = %+v", hubs)
		}
		for _, hub := range hubs {
			if hub.Symbol == "ETH" || hub.Symbol == "UNI" {
				t.Fatalf("hub %s should be excluded", hub.Symbol)
			}
		}
		if capped := autoHubCandidates(input, 2); len(capped) != 2 {
			t.Fatalf("capped hubs = %d want 2", len(capped))
		}
	})

	t.Run("cross chain", func(t *testing.T) {
		input := multiHopInput(t, "eip155:1", "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp", "ETH", "SOL")
		hubs := autoHubCandidates(input, 4)
		if len(hubs) != 4 {
			t.Fatalf("hubs = %d want 4: %+v", len(hubs), hubs)
		}
		if hubs[0].Symbol != "USDC" || !strings.HasPrefix(hubs[0].ChainID, "solana:") {
			t.Fatalf("first hub should be destination-chain USDC, got %+v", hubs[0])
		}
		for _, hub := range hubs {
			if hub.Symbol == "ETH" || hub.Symbol == "SOL" {
				t.Fatalf("hub %s should be excluded", hub.Symbol)
			}
		}
	})
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
