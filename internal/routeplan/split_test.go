package routeplan

import (
	"context"
	"errors"
	"sort"
	"sync"
	"testing"

	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/routing"
)

func TestSplitBaseUnits(t *testing.T) {
	chunks, err := SplitBaseUnits("100000000", 3)
	if err != nil {
		t.Fatalf("SplitBaseUnits: %v", err)
	}
	if len(chunks) != 3 || chunks[0] != "33333334" || chunks[1] != "33333333" || chunks[2] != "33333333" {
		t.Fatalf("chunks = %v", chunks)
	}
	// Remainder distributed to the first chunks.
	chunks, err = SplitBaseUnits("10", 4)
	if err != nil {
		t.Fatalf("SplitBaseUnits small: %v", err)
	}
	if len(chunks) != 4 || chunks[0] != "3" || chunks[1] != "3" || chunks[2] != "2" || chunks[3] != "2" {
		t.Fatalf("small chunks = %v", chunks)
	}
	// Amount smaller than legs yields fewer positive chunks.
	chunks, err = SplitBaseUnits("3", 4)
	if err != nil {
		t.Fatalf("SplitBaseUnits tiny: %v", err)
	}
	if len(chunks) != 3 {
		t.Fatalf("tiny chunks = %v", chunks)
	}
	for _, bad := range []struct {
		total string
		legs  int
	}{
		{"0", 2},
		{"-5", 2},
		{"abc", 2},
		{"10", 0},
	} {
		if _, err := SplitBaseUnits(bad.total, bad.legs); err == nil {
			t.Errorf("SplitBaseUnits(%q, %d) should fail", bad.total, bad.legs)
		}
	}
}

func TestSumAmountsAndAddUSD(t *testing.T) {
	sum, err := SumAmounts([]string{"10.5", "20.25", ""}, 6)
	if err != nil {
		t.Fatalf("SumAmounts: %v", err)
	}
	if sum != "30.75" {
		t.Fatalf("sum = %q want 30.75", sum)
	}
	if _, err := SumAmounts(nil, 6); err == nil {
		t.Fatal("empty sum should fail")
	}
	if _, err := SumAmounts([]string{"bad"}, 6); err == nil {
		t.Fatal("invalid sum should fail")
	}
	usd, err := AddUSD([]string{"10.10", "0.2"})
	if err != nil {
		t.Fatalf("AddUSD: %v", err)
	}
	if usd != "10.3" {
		t.Fatalf("usd = %q want 10.3", usd)
	}
	empty, err := AddUSD(nil)
	if err != nil || empty != "" {
		t.Fatalf("empty usd = (%q, %v)", empty, err)
	}
}

func baseReq() models.QuoteRequest {
	return models.QuoteRequest{
		FromChainID: "eip155:1",
		ToChainID:   "eip155:1",
		FromToken:   "ETH",
		ToToken:     "USDC",
		Amount:      "1",
		Side:        models.SideExactIn,
	}
}

func testQuote(id, provider, amountIn, amountOut, amountOutUSD string, eta int) models.Quote {
	return models.Quote{
		ID:           id,
		Provider:     provider,
		Executable:   true,
		AmountIn:     amountIn,
		AmountOut:    amountOut,
		AmountOutUSD: amountOutUSD,
		ETA:          eta,
		Fees:         models.FeeBreakdown{TotalUSD: "1"},
		Risk:         models.RiskAssessment{Level: "low"},
	}
}

func TestPlanRecommendsSplitWhenBetter(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	fetch := func(_ context.Context, req models.QuoteRequest) ([]models.Quote, []string, error) {
		mu.Lock()
		calls = append(calls, req.Amount)
		mu.Unlock()
		switch req.Amount {
		case "1":
			// Direct best output is 1900, split legs 10.5+20.25 => 1000+1100 = 2100? use larger.
			return []models.Quote{
				testQuote("direct-1", "lifi", "1", "10000", "10000", 60),
				testQuote("direct-2", "rango", "1", "9900", "9900", 30),
			}, nil, nil
		default:
			return []models.Quote{
				testQuote("leg-a", "lifi", req.Amount, "6000", "6000", 60),
			}, nil, nil
		}
	}
	plan, err := Plan(context.Background(), baseReq(), 18, 6, Options{
		Legs:     2,
		Strategy: routing.BestOutput,
		IDPrefix: "split-RQ1",
	}, fetch)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(calls) != 3 {
		t.Fatalf("fetch calls = %v want direct + 2 legs", calls)
	}
	if !plan.Feasible || plan.LegsFeasible != 2 || plan.Atomic {
		t.Fatalf("plan feasibility = %+v", plan)
	}
	if plan.Direct == nil || plan.Direct.AmountOut != "10000" || plan.Direct.QuoteID != "split-RQ1-direct" {
		t.Fatalf("direct = %+v", plan.Direct)
	}
	if len(plan.Legs) != 2 || plan.Legs[0].AmountIn != "0.5" || plan.Legs[1].AmountIn != "0.5" {
		t.Fatalf("legs = %+v", plan.Legs)
	}
	if plan.Legs[0].QuoteID != "split-RQ1-leg1" || plan.Legs[1].QuoteID != "split-RQ1-leg2" {
		t.Fatalf("leg ids = %q / %q", plan.Legs[0].QuoteID, plan.Legs[1].QuoteID)
	}
	if plan.SplitAmountOut != "12000" || plan.SplitAmountOutUSD != "12000" {
		t.Fatalf("split totals = %q / %q", plan.SplitAmountOut, plan.SplitAmountOutUSD)
	}
	if plan.TotalETASeconds != 120 {
		t.Fatalf("total eta = %d want 120", plan.TotalETASeconds)
	}
	if plan.Recommended != RecommendSplit {
		t.Fatalf("recommended = %q", plan.Recommended)
	}
	if plan.ImprovementAmountOut != "2000" || plan.ImprovementPercent != "20" {
		t.Fatalf("improvement = %q / %q", plan.ImprovementAmountOut, plan.ImprovementPercent)
	}
	if plan.Legs[0].Quote == nil {
		t.Fatal("leg quote should remain available for caching")
	}
}

func TestPlanRecommendsDirectWhenSplitNotBetter(t *testing.T) {
	fetch := func(_ context.Context, req models.QuoteRequest) ([]models.Quote, []string, error) {
		if req.Amount == "1" {
			return []models.Quote{testQuote("direct", "lifi", "1", "10000", "10000", 60)}, nil, nil
		}
		return []models.Quote{testQuote("leg", "lifi", req.Amount, "4000", "4000", 60)}, nil, nil
	}
	plan, err := Plan(context.Background(), baseReq(), 18, 6, Options{Legs: 2}, fetch)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if !plan.Feasible || plan.Recommended != RecommendDirect {
		t.Fatalf("plan = %+v", plan)
	}
	if plan.ImprovementAmountOut != "" || plan.ImprovementPercent != "" {
		t.Fatalf("unexpected improvement: %q / %q", plan.ImprovementAmountOut, plan.ImprovementPercent)
	}
}

func TestPlanHandlesMissingLeg(t *testing.T) {
	var legCalls int
	var mu sync.Mutex
	fetch := func(_ context.Context, req models.QuoteRequest) ([]models.Quote, []string, error) {
		if req.Amount == "1" {
			return []models.Quote{testQuote("direct", "lifi", "1", "10000", "10000", 60)}, nil, nil
		}
		mu.Lock()
		legCalls++
		call := legCalls
		mu.Unlock()
		if call == 1 {
			return nil, []string{"leg1 warning"}, errors.New("provider down")
		}
		return nil, nil, nil
	}
	plan, err := Plan(context.Background(), baseReq(), 18, 6, Options{Legs: 2}, fetch)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if plan.Feasible || plan.LegsFeasible != 0 || plan.Recommended != RecommendDirect {
		t.Fatalf("plan = %+v", plan)
	}
	errorsSeen := []string{plan.Legs[0].Error, plan.Legs[1].Error}
	sort.Strings(errorsSeen)
	if len(plan.Legs) != 2 || errorsSeen[0] != "no executable quote available" || errorsSeen[1] != "provider down" {
		t.Fatalf("legs = %+v", plan.Legs)
	}
	if plan.SplitAmountOut != "" {
		t.Fatalf("split amount should be empty: %q", plan.SplitAmountOut)
	}
}

func TestPlanHandlesNoRoutes(t *testing.T) {
	fetch := func(context.Context, models.QuoteRequest) ([]models.Quote, []string, error) {
		return []models.Quote{{ID: "mock", Provider: "mock", Executable: false, AmountOut: "999"}}, nil, nil
	}
	plan, err := Plan(context.Background(), baseReq(), 18, 6, Options{Legs: 2}, fetch)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if plan.Direct != nil || plan.Feasible || plan.Recommended != RecommendNone {
		t.Fatalf("plan = %+v", plan)
	}
}

func TestPlanValidatesLegsAndAmount(t *testing.T) {
	noop := func(context.Context, models.QuoteRequest) ([]models.Quote, []string, error) { return nil, nil, nil }
	if _, err := Plan(context.Background(), baseReq(), 18, 6, Options{Legs: 1}, noop); err == nil {
		t.Fatal("legs=1 should fail")
	}
	if _, err := Plan(context.Background(), baseReq(), 18, 6, Options{Legs: 5}, noop); err == nil {
		t.Fatal("legs=5 should fail")
	}
	req := baseReq()
	req.Amount = "0.000000000000000001" // 1 wei -> cannot split into 2 legs
	if _, err := Plan(context.Background(), req, 18, 6, Options{Legs: 2}, noop); !errors.Is(err, ErrAmountTooSmall) {
		t.Fatalf("tiny amount err = %v want ErrAmountTooSmall", err)
	}
	req = baseReq()
	req.Amount = "1"
	if _, err := Plan(context.Background(), req, 18, 6, Options{Legs: 2}, nil); err == nil {
		t.Fatal("nil fetcher should fail")
	}
}

func TestPlanUsesLowestRiskStrategyWithScores(t *testing.T) {
	fetch := func(_ context.Context, req models.QuoteRequest) ([]models.Quote, []string, error) {
		return []models.Quote{
			{ID: "rango", Provider: "rango", Executable: true, AmountOut: "100", AmountIn: req.Amount, Risk: models.RiskAssessment{Level: "low"}},
			{ID: "lifi", Provider: "lifi", Executable: true, AmountOut: "90", AmountIn: req.Amount, Risk: models.RiskAssessment{Level: "low"}},
		}, nil, nil
	}
	plan, err := Plan(context.Background(), baseReq(), 18, 6, Options{
		Legs:     2,
		Strategy: routing.LowestRisk,
		Scores:   map[string]float64{"lifi": 95, "rango": 70},
	}, fetch)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if plan.Direct == nil || plan.Direct.Provider != "lifi" {
		t.Fatalf("lowest_risk should pick higher-scored lifi: %+v", plan.Direct)
	}
	if plan.Legs[0].Provider != "lifi" {
		t.Fatalf("leg provider = %q want lifi", plan.Legs[0].Provider)
	}
}
