package alerts

import (
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/pricing"
)

// NormalizeConditions validates and normalizes alert thresholds.
func NormalizeConditions(c Conditions) (Conditions, error) {
	out := Conditions{
		MinAmountOut: strings.TrimSpace(c.MinAmountOut),
		MinRate:      strings.TrimSpace(c.MinRate),
		MaxFeeUSD:    strings.TrimSpace(c.MaxFeeUSD),
		MaxETA:       c.MaxETA,
	}
	for _, field := range []struct {
		name  string
		value *string
	}{
		{"min_amount_out", &out.MinAmountOut},
		{"min_rate", &out.MinRate},
		{"max_fee_usd", &out.MaxFeeUSD},
	} {
		if *field.value == "" {
			continue
		}
		normalized, err := pricing.NormalizeDecimalString(*field.value)
		if err != nil || normalized == "0" {
			return Conditions{}, fmt.Errorf("%s must be a positive decimal number", field.name)
		}
		*field.value = normalized
	}
	if out.MaxETA < 0 {
		return Conditions{}, fmt.Errorf("max_eta_seconds must be positive")
	}
	if out.IsEmpty() {
		return Conditions{}, fmt.Errorf("at least one alert condition is required")
	}
	return out, nil
}

// Evaluation is the result of comparing a quote against an alert.
type Evaluation struct {
	Triggered bool
	Reason    string
	Message   string
	Snapshot  QuoteSnapshot
}

// Evaluate checks every configured condition against one executable quote.
func Evaluate(alert Alert, quote models.Quote, now time.Time) Evaluation {
	source := EffectiveSource(alert.Source)
	snapshot := QuoteSnapshot{
		Provider:     strings.TrimSpace(quote.Provider),
		QuoteID:      strings.TrimSpace(quote.ID),
		Source:       source,
		KycRating:    strings.TrimSpace(quote.KycRating),
		AmountOut:    strings.TrimSpace(quote.AmountOut),
		AmountOutUSD: strings.TrimSpace(quote.AmountOutUSD),
		FeeUSD:       QuoteFeeUSD(quote),
		ETA:          quote.ETA,
		RiskLevel:    strings.TrimSpace(quote.Risk.Level),
		ObservedAt:   now.UTC(),
	}
	if source == SourceDirect {
		fixed := quote.Fixed
		snapshot.Fixed = &fixed
	}
	if len(quote.Risk.Flags) > 0 {
		snapshot.RiskFlags = append([]string(nil), quote.Risk.Flags...)
	}
	rate, rateString, rateErr := ComputeRate(alert.Amount, quote.AmountOut)
	if rateErr == nil {
		snapshot.Rate = rateString
	}

	var failures []string
	if alert.Conditions.MinAmountOut != "" {
		cmp, err := pricing.Compare(snapshot.AmountOut, alert.Conditions.MinAmountOut)
		switch {
		case err != nil:
			failures = append(failures, "amount out unavailable")
		case cmp < 0:
			failures = append(failures, fmt.Sprintf("amount out %s is below target %s", snapshot.AmountOut, alert.Conditions.MinAmountOut))
		}
	}
	if alert.Conditions.MinRate != "" {
		target, ok := new(big.Rat).SetString(alert.Conditions.MinRate)
		if !ok || rateErr != nil {
			failures = append(failures, "exchange rate unavailable")
		} else if rate.Cmp(target) < 0 {
			failures = append(failures, fmt.Sprintf("rate %s is below target %s", rateString, alert.Conditions.MinRate))
		}
	}
	if alert.Conditions.MaxFeeUSD != "" {
		if snapshot.FeeUSD == "" {
			failures = append(failures, "fee data unavailable")
		} else if cmp, err := pricing.Compare(snapshot.FeeUSD, alert.Conditions.MaxFeeUSD); err != nil {
			failures = append(failures, "fee data unavailable")
		} else if cmp > 0 {
			failures = append(failures, fmt.Sprintf("fee $%s is above max $%s", snapshot.FeeUSD, alert.Conditions.MaxFeeUSD))
		}
	}
	if alert.Conditions.MaxETA > 0 {
		switch {
		case quote.ETA <= 0:
			failures = append(failures, "ETA unavailable")
		case quote.ETA > alert.Conditions.MaxETA:
			failures = append(failures, fmt.Sprintf("ETA %ds is above max %ds", quote.ETA, alert.Conditions.MaxETA))
		}
	}

	if len(failures) > 0 {
		return Evaluation{
			Triggered: false,
			Reason:    "conditions not met: " + strings.Join(failures, "; "),
			Snapshot:  snapshot,
		}
	}

	label := "Best route"
	if source == SourceDirect {
		label = "Direct route"
	}
	detail := fmt.Sprintf("%s via %s: %s %s", label, snapshot.Provider, snapshot.AmountOut, alert.ToToken.Symbol)
	if snapshot.Rate != "" {
		detail += fmt.Sprintf(" at %s %s per %s", snapshot.Rate, alert.ToToken.Symbol, alert.FromToken.Symbol)
	}
	if snapshot.FeeUSD != "" {
		detail += fmt.Sprintf(", fee $%s", snapshot.FeeUSD)
	}
	if snapshot.ETA > 0 {
		detail += fmt.Sprintf(", ETA %ds", snapshot.ETA)
	}
	return Evaluation{
		Triggered: true,
		Reason:    "",
		Message:   detail,
		Snapshot:  snapshot,
	}
}

// Apply updates an alert with evaluation results and reports whether this
// evaluation newly triggered the alert.
func Apply(alert *Alert, evaluation Evaluation, now time.Time) bool {
	now = now.UTC()
	alert.LastCheckedAt = &now
	snapshot := evaluation.Snapshot
	alert.LastQuote = &snapshot
	if !evaluation.Triggered {
		alert.LastError = evaluation.Reason
		return false
	}
	alert.LastError = ""
	if alert.Status == StatusTriggered {
		return false
	}
	triggeredAt := now
	alert.Status = StatusTriggered
	alert.TriggeredAt = &triggeredAt
	alert.Notifications = append(alert.Notifications, Notification{
		TriggeredAt: triggeredAt,
		Message:     evaluation.Message,
		Quote:       &snapshot,
	})
	return true
}

// ComputeRate returns the output-per-input rate as a rational and as a
// normalized decimal string.
func ComputeRate(amountIn, amountOut string) (*big.Rat, string, error) {
	in, ok := new(big.Rat).SetString(strings.TrimSpace(amountIn))
	if !ok || in.Sign() <= 0 {
		return nil, "", fmt.Errorf("invalid input amount %q", amountIn)
	}
	out, ok := new(big.Rat).SetString(strings.TrimSpace(amountOut))
	if !ok || out.Sign() < 0 {
		return nil, "", fmt.Errorf("invalid output amount %q", amountOut)
	}
	rate := new(big.Rat).Quo(out, in)
	formatted, err := pricing.NormalizeDecimalString(rate.FloatString(18))
	if err != nil {
		return rate, rate.FloatString(18), nil
	}
	return rate, formatted, nil
}

// QuoteFeeUSD returns the quote's total fee in USD, summing explicit fee
// components when the provider did not supply a total.
func QuoteFeeUSD(quote models.Quote) string {
	if total := strings.TrimSpace(quote.Fees.TotalUSD); total != "" {
		return total
	}
	parts := []string{
		strings.TrimSpace(quote.Fees.GasUSD),
		strings.TrimSpace(quote.Fees.BridgeFeeUSD),
		strings.TrimSpace(quote.Fees.ProtocolFeeUSD),
		strings.TrimSpace(quote.Fees.IntegratorFeeUSD),
	}
	sum := new(big.Rat)
	hasValue := false
	for _, part := range parts {
		if part == "" {
			continue
		}
		value, ok := new(big.Rat).SetString(part)
		if !ok {
			continue
		}
		sum.Add(sum, value)
		hasValue = true
	}
	if !hasValue {
		return ""
	}
	formatted, err := pricing.NormalizeDecimalString(sum.FloatString(8))
	if err != nil {
		return sum.FloatString(8)
	}
	return formatted
}
