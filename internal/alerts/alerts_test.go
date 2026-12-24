package alerts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

func baseAlert() Alert {
	return Alert{
		FromChainID: "eip155:1",
		ToChainID:   "eip155:1",
		FromToken:   models.TokenRef{Symbol: "ETH", Decimals: 18},
		ToToken:     models.TokenRef{Symbol: "USDC", Decimals: 6},
		Amount:      "1",
		Strategy:    "best_output",
		Status:      StatusActive,
		Conditions:  Conditions{MinAmountOut: "1900", MaxFeeUSD: "2", MaxETA: 120},
	}
}

func TestNormalizeConditions(t *testing.T) {
	got, err := NormalizeConditions(Conditions{MinAmountOut: " 1900.00 ", MinRate: "1900", MaxFeeUSD: "0.5", MaxETA: 120})
	if err != nil {
		t.Fatalf("NormalizeConditions: %v", err)
	}
	if got.MinAmountOut != "1900" || got.MinRate != "1900" || got.MaxFeeUSD != "0.5" || got.MaxETA != 120 {
		t.Fatalf("normalized = %+v", got)
	}
	for _, bad := range []Conditions{
		{},
		{MinAmountOut: "0"},
		{MinRate: "-1"},
		{MaxFeeUSD: "abc"},
		{MaxETA: -1},
	} {
		if _, err := NormalizeConditions(bad); err == nil {
			t.Errorf("NormalizeConditions(%+v) should fail", bad)
		}
	}
}

func TestEvaluateTriggersWhenAllConditionsMatch(t *testing.T) {
	alert := baseAlert()
	quote := models.Quote{
		ID:         "q1",
		Provider:   "lifi",
		Executable: true,
		AmountOut:  "2000",
		ETA:        60,
		Fees:       models.FeeBreakdown{TotalUSD: "1.25"},
		Risk:       models.RiskAssessment{Level: "low"},
	}
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	eval := Evaluate(alert, quote, now)
	if !eval.Triggered {
		t.Fatalf("expected trigger, got reason %q", eval.Reason)
	}
	if eval.Snapshot.Rate != "2000" || eval.Snapshot.FeeUSD != "1.25" || eval.Snapshot.Provider != "lifi" {
		t.Fatalf("snapshot = %+v", eval.Snapshot)
	}
	if !strings.Contains(eval.Message, "Best route via lifi: 2000 USDC") {
		t.Fatalf("message = %q", eval.Message)
	}
	if !Apply(&alert, eval, now) {
		t.Fatal("Apply should report a new trigger")
	}
	if alert.Status != StatusTriggered || alert.TriggeredAt == nil || !alert.TriggeredAt.Equal(now) {
		t.Fatalf("alert status = %+v", alert)
	}
	if len(alert.Notifications) != 1 || alert.LastQuote == nil || alert.LastQuote.Rate != "2000" {
		t.Fatalf("alert notification = %+v", alert)
	}
	if alert.LastError != "" {
		t.Fatalf("last error = %q", alert.LastError)
	}
}

func TestEvaluateDoesNotTriggerOnUnmetConditions(t *testing.T) {
	alert := baseAlert()
	now := time.Now().UTC()
	cases := []struct {
		name    string
		quote   models.Quote
		wantErr string
	}{
		{
			name:    "amount below target",
			quote:   models.Quote{Provider: "lifi", AmountOut: "1800", ETA: 60, Fees: models.FeeBreakdown{TotalUSD: "1"}, Risk: models.RiskAssessment{Level: "low"}},
			wantErr: "below target 1900",
		},
		{
			name:    "fee above max",
			quote:   models.Quote{Provider: "lifi", AmountOut: "2000", ETA: 60, Fees: models.FeeBreakdown{TotalUSD: "3.5"}, Risk: models.RiskAssessment{Level: "low"}},
			wantErr: "fee $3.5 is above max $2",
		},
		{
			name:    "fee missing",
			quote:   models.Quote{Provider: "lifi", AmountOut: "2000", ETA: 60, Risk: models.RiskAssessment{Level: "low"}},
			wantErr: "fee data unavailable",
		},
		{
			name:    "eta too long",
			quote:   models.Quote{Provider: "lifi", AmountOut: "2000", ETA: 600, Fees: models.FeeBreakdown{TotalUSD: "1"}, Risk: models.RiskAssessment{Level: "low"}},
			wantErr: "ETA 600s is above max 120s",
		},
		{
			name:    "eta unknown",
			quote:   models.Quote{Provider: "lifi", AmountOut: "2000", Fees: models.FeeBreakdown{TotalUSD: "1"}, Risk: models.RiskAssessment{Level: "low"}},
			wantErr: "ETA unavailable",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			eval := Evaluate(alert, tc.quote, now)
			if eval.Triggered {
				t.Fatalf("should not trigger: %+v", eval)
			}
			if !strings.Contains(eval.Reason, tc.wantErr) {
				t.Fatalf("reason = %q want substring %q", eval.Reason, tc.wantErr)
			}
			if Apply(&alert, eval, now) {
				t.Fatal("Apply should not trigger")
			}
			if alert.Status != StatusActive || alert.LastError == "" {
				t.Fatalf("alert = %+v", alert)
			}
		})
	}
}

func TestEvaluateMinRate(t *testing.T) {
	alert := baseAlert()
	alert.Conditions = Conditions{MinRate: "2000"}
	now := time.Now().UTC()
	quote := models.Quote{Provider: "lifi", AmountOut: "1900", ETA: 60, Fees: models.FeeBreakdown{TotalUSD: "1"}, Risk: models.RiskAssessment{Level: "low"}}
	eval := Evaluate(alert, quote, now)
	if eval.Triggered || !strings.Contains(eval.Reason, "rate 1900 is below target 2000") {
		t.Fatalf("eval = %+v", eval)
	}
	quote.AmountOut = "2000"
	if eval = Evaluate(alert, quote, now); !eval.Triggered {
		t.Fatalf("expected trigger at target rate: %+v", eval)
	}
}

func TestQuoteFeeUSDFallsBackToComponents(t *testing.T) {
	quote := models.Quote{
		Fees: models.FeeBreakdown{GasUSD: "0.5", BridgeFeeUSD: "0.25", ProtocolFeeUSD: "0.25", IntegratorFeeUSD: "0.1"},
	}
	if got := QuoteFeeUSD(quote); got != "1.1" {
		t.Fatalf("fee = %q want 1.1", got)
	}
	if got := QuoteFeeUSD(models.Quote{Fees: models.FeeBreakdown{TotalUSD: "2.5", GasUSD: "9"}}); got != "2.5" {
		t.Fatalf("fee = %q want total 2.5", got)
	}
	if got := QuoteFeeUSD(models.Quote{}); got != "" {
		t.Fatalf("fee = %q want empty", got)
	}
}

func TestStoreCRUDPersistenceAndRearm(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "alerts.json")
	store, err := NewStore(Options{Path: path, Max: 2})
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	alert, err := store.Create(baseAlert())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if !strings.HasPrefix(alert.ID, "alt-") || alert.Status != StatusActive || alert.CreatedAt.IsZero() {
		t.Fatalf("created alert = %+v", alert)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("alerts file not created: %v", err)
	}
	second, err := store.Create(baseAlert())
	if err != nil {
		t.Fatalf("create second: %v", err)
	}
	if _, err := store.Create(baseAlert()); err != ErrLimitReached {
		t.Fatalf("limit error = %v want %v", err, ErrLimitReached)
	}

	// Persist reload sees both alerts with active status.
	reloaded, err := NewStore(Options{Path: path, Max: 2})
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	got := reloaded.List([]string{alert.ID, second.ID})
	if len(got) != 2 || got[0].ID != alert.ID || got[1].ID != second.ID {
		t.Fatalf("listed = %+v", got)
	}

	// Trigger the first alert and verify persistence + rearm.
	now := time.Now().UTC()
	triggered, err := store.Update(alert.ID, func(a *Alert) error {
		eval := Evaluation{
			Triggered: true,
			Message:   "triggered",
			Snapshot:  QuoteSnapshot{Provider: "lifi", AmountOut: "2000", Rate: "2000", ObservedAt: now},
		}
		Apply(a, eval, now)
		return nil
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if triggered.Status != StatusTriggered || len(triggered.Notifications) != 1 {
		t.Fatalf("triggered = %+v", triggered)
	}
	if active := store.ListActive(); len(active) != 1 || active[0].ID != second.ID {
		t.Fatalf("active = %+v", active)
	}
	rearmed, err := store.Rearm(alert.ID)
	if err != nil {
		t.Fatalf("rearm: %v", err)
	}
	if rearmed.Status != StatusActive || rearmed.TriggeredAt != nil || len(rearmed.Notifications) != 0 {
		t.Fatalf("rearmed = %+v", rearmed)
	}
	if active := store.ListActive(); len(active) != 2 {
		t.Fatalf("active after rearm = %+v", active)
	}

	deleted, err := store.Delete(second.ID)
	if err != nil || !deleted {
		t.Fatalf("delete = (%v, %v)", deleted, err)
	}
	if _, ok := store.Get(second.ID); ok {
		t.Fatal("deleted alert still present")
	}
	if deleted, _ := store.Delete("missing"); deleted {
		t.Fatal("deleting missing alert should be false")
	}
	if _, err := store.Rearm("missing"); err != ErrNotFound {
		t.Fatalf("rearm missing err = %v", err)
	}
	if got := store.List(nil); len(got) != 0 {
		t.Fatalf("empty list = %+v", got)
	}
}

func TestNormalizeSource(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  string
	}{
		{"", SourceWallet},
		{" wallet ", SourceWallet},
		{"DIRECT", SourceDirect},
	} {
		got, err := NormalizeSource(tc.input)
		if err != nil || got != tc.want {
			t.Fatalf("NormalizeSource(%q) = (%q, %v), want %q", tc.input, got, err, tc.want)
		}
	}
	if _, err := NormalizeSource("bridge"); err == nil {
		t.Fatal("NormalizeSource should reject unknown sources")
	}
	if EffectiveSource("") != SourceWallet || EffectiveSource("direct") != SourceDirect {
		t.Fatal("EffectiveSource mismatch")
	}
}

func TestEvaluateDirectSnapshotIncludesSourceAndRiskDetails(t *testing.T) {
	alert := baseAlert()
	alert.Source = SourceDirect
	alert.Conditions = Conditions{MinAmountOut: "9000", MaxETA: 900}
	quote := models.Quote{
		ID:         "dq1",
		Provider:   "changenow",
		Executable: true,
		Fixed:      true,
		KycRating:  "low",
		AmountOut:  "9500",
		ETA:        600,
		Risk:       models.RiskAssessment{Level: "medium", Flags: []string{"third_party_custody", "non_atomic"}},
	}
	eval := Evaluate(alert, quote, time.Now().UTC())
	if !eval.Triggered {
		t.Fatalf("expected direct trigger, got %q", eval.Reason)
	}
	if !strings.HasPrefix(eval.Message, "Direct route via changenow") {
		t.Fatalf("message = %q", eval.Message)
	}
	if eval.Snapshot.Source != SourceDirect || eval.Snapshot.Fixed == nil || !*eval.Snapshot.Fixed {
		t.Fatalf("snapshot source/fixed = %+v", eval.Snapshot)
	}
	if eval.Snapshot.KycRating != "low" || len(eval.Snapshot.RiskFlags) != 2 {
		t.Fatalf("snapshot kyc/risk = %+v", eval.Snapshot)
	}
}
