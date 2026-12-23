package routing

import (
	"testing"

	"github.com/lfaoro/swap/internal/models"
)

func quote(id, provider, amountOut string, eta int, risk string, flags []string, steps int, fixed bool) models.Quote {
	q := models.Quote{
		ID:         id,
		Provider:   provider,
		Executable: true,
		AmountOut:  amountOut,
		ETA:        eta,
		Risk:       models.RiskAssessment{Level: risk, Flags: flags},
		Fixed:      fixed,
	}
	for i := 0; i < steps; i++ {
		q.Route = append(q.Route, models.RouteStep{Type: "swap"})
	}
	return q
}

func quoteIDs(quotes []models.Quote) []string {
	out := make([]string, len(quotes))
	for i, q := range quotes {
		out[i] = q.ID
	}
	return out
}

func assertOrder(t *testing.T, quotes []models.Quote, want []string) {
	t.Helper()
	got := quoteIDs(quotes)
	if len(got) != len(want) {
		t.Fatalf("order = %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order = %v want %v", got, want)
		}
	}
}

func TestParse(t *testing.T) {
	cases := map[string]Strategy{
		"":             BestOutput,
		"best_output":  BestOutput,
		"best":         BestOutput,
		"cheapest":     BestOutput,
		"fastest":      Fastest,
		"speed":        Fastest,
		"lowest_risk":  LowestRisk,
		"lowest-risk":  LowestRisk,
		"safest":       LowestRisk,
		"fewest_steps": FewestSteps,
		"steps":        FewestSteps,
		"fixed_rate":   FixedRate,
		"FIXED-RATE":   FixedRate,
	}
	for raw, want := range cases {
		got, ok := Parse(raw)
		if !ok || got != want {
			t.Errorf("Parse(%q) = (%q, %v), want %q", raw, got, ok, want)
		}
	}
	if _, ok := Parse("not-a-strategy"); ok {
		t.Error("Parse(not-a-strategy) should fail")
	}
}

func TestSortBestOutputDefault(t *testing.T) {
	quotes := []models.Quote{
		{ID: "mock", Provider: "mock", Executable: false, AmountOut: "999999"},
		quote("slow", "lifi", "100", 600, "low", nil, 2, false),
		quote("best", "lifi", "105", 300, "medium", []string{"long_eta"}, 2, false),
		quote("fast", "rango", "100", 60, "low", nil, 2, false),
	}
	reason := Sort(quotes, BestOutput, nil)
	assertOrder(t, quotes, []string{"best", "fast", "slow", "mock"})
	if reason != BestOutput.Description() {
		t.Fatalf("reason = %q", reason)
	}
}

func TestSortFastest(t *testing.T) {
	quotes := []models.Quote{
		quote("unknown", "lifi", "500", 0, "low", nil, 1, false),
		quote("slow", "lifi", "900", 1200, "low", nil, 1, false),
		quote("fast", "rango", "700", 120, "low", nil, 1, false),
		quote("fast2", "bungee", "800", 120, "low", nil, 1, false),
	}
	Sort(quotes, Fastest, nil)
	assertOrder(t, quotes, []string{"fast2", "fast", "slow", "unknown"})
}

func TestSortLowestRiskUsesProviderScoreTieBreaker(t *testing.T) {
	quotes := []models.Quote{
		quote("high", "lifi", "200", 60, "high", []string{"high_impact"}, 2, false),
		quote("medium", "lifi", "190", 60, "medium", []string{"long_eta"}, 2, false),
		quote("low-b", "rango", "150", 900, "low", nil, 2, false),
		quote("low-a", "lifi", "140", 1200, "low", nil, 2, false),
		quote("low-flags", "bungee", "130", 60, "low", []string{"placeholder_address"}, 2, false),
	}
	scores := map[string]float64{"lifi": 91, "rango": 80}
	Sort(quotes, LowestRisk, scores)
	assertOrder(t, quotes, []string{"low-a", "low-b", "low-flags", "medium", "high"})
}

func TestSortLowestRiskWithoutScoresFallsBackToOutput(t *testing.T) {
	quotes := []models.Quote{
		quote("a", "lifi", "150", 60, "low", nil, 1, false),
		quote("b", "rango", "170", 60, "low", nil, 1, false),
	}
	Sort(quotes, LowestRisk, nil)
	assertOrder(t, quotes, []string{"b", "a"})
}

func TestSortFewestSteps(t *testing.T) {
	quotes := []models.Quote{
		quote("two-steps", "lifi", "900", 60, "low", nil, 2, false),
		quote("one-step", "rango", "700", 300, "low", nil, 1, false),
		quote("one-step-better", "bungee", "750", 300, "low", nil, 1, false),
		{ID: "no-route", Provider: "custom", Executable: true, AmountOut: "999", Risk: models.RiskAssessment{Level: "low"}},
	}
	Sort(quotes, FewestSteps, nil)
	assertOrder(t, quotes, []string{"one-step-better", "one-step", "two-steps", "no-route"})
}

func TestSortFixedRate(t *testing.T) {
	quotes := []models.Quote{
		quote("floating", "lifi", "1000", 60, "low", nil, 1, false),
		quote("fixed-low", "rango", "900", 60, "low", nil, 1, true),
		quote("fixed-high", "bungee", "950", 60, "low", nil, 1, true),
	}
	reason := Sort(quotes, FixedRate, nil)
	assertOrder(t, quotes, []string{"fixed-high", "fixed-low", "floating"})
	if reason == "" {
		t.Fatal("expected reason")
	}

	onlyFloating := []models.Quote{
		quote("a", "lifi", "100", 60, "low", nil, 1, false),
		quote("b", "rango", "120", 60, "low", nil, 1, false),
	}
	reason = Sort(onlyFloating, FixedRate, nil)
	assertOrder(t, onlyFloating, []string{"b", "a"})
	if reason != "No executable fixed-rate quote available; ranked by highest output instead." {
		t.Fatalf("fallback reason = %q", reason)
	}
}

func TestSortKeepsNonExecutableLast(t *testing.T) {
	quotes := []models.Quote{
		{ID: "mock", Provider: "mock", Executable: false, AmountOut: "999999", Risk: models.RiskAssessment{Level: "low"}},
		quote("real", "lifi", "100", 600, "high", []string{"high_impact"}, 3, false),
	}
	Sort(quotes, LowestRisk, nil)
	assertOrder(t, quotes, []string{"real", "mock"})
}
