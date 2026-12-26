package directswap

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/pricing"
	"github.com/lfaoro/swap/internal/tokens"
)

const providerTypeDirect = "direct"

// ResolvedRequest bundles a validated direct-transfer request.
type ResolvedRequest struct {
	FromChain chains.Chain
	ToChain   chains.Chain
	FromToken tokens.Token
	ToToken   tokens.Token
	Amount    string
	Recipient string
	RefundTo  string
}

// Quote is a normalized direct-transfer quote from one provider.
type Quote struct {
	Provider      string                `json:"provider"`
	ProviderType  string                `json:"provider_type"`
	QuoteID       string                `json:"quote_id,omitempty"`
	Executable    bool                  `json:"executable"`
	ExecutionMode string                `json:"execution_mode,omitempty"`
	Fixed         bool                  `json:"fixed,omitempty"`
	FromChainID   string                `json:"from_chain_id"`
	ToChainID     string                `json:"to_chain_id"`
	FromToken     models.TokenRef       `json:"from_token"`
	ToToken       models.TokenRef       `json:"to_token"`
	AmountIn      string                `json:"amount_in"`
	AmountOut     string                `json:"amount_out"`
	AmountOutUSD  string                `json:"amount_out_usd,omitempty"`
	Rate          string                `json:"rate,omitempty"`
	MinAmount     string                `json:"min_amount,omitempty"`
	MaxAmount     string                `json:"max_amount,omitempty"`
	ETA           int                   `json:"eta_seconds,omitempty"`
	ExpiresAt     *time.Time            `json:"expires_at,omitempty"`
	KycRating     string                `json:"kyc_rating,omitempty"`
	KycRequired   *bool                 `json:"kyc_required,omitempty"`
	Custodial     bool                  `json:"custodial"`
	RefundPolicy  string                `json:"refund_policy,omitempty"`
	TermsURL      string                `json:"terms_url,omitempty"`
	Risk          models.RiskAssessment `json:"risk"`
	Warnings      []string              `json:"warnings,omitempty"`
}

var (
	// ErrAmountBelowMinimum is returned when the amount is below the provider
	// minimum.
	ErrAmountBelowMinimum = errors.New("amount below provider minimum")
	// ErrAmountAboveMaximum is returned when the amount exceeds the provider
	// maximum.
	ErrAmountAboveMaximum = errors.New("amount above provider maximum")
)

// Disclosures returns the risk and compliance notices that apply to every
// direct-transfer order.
func Disclosures() []string {
	return []string{
		"Direct transfer orders are custodial while in progress: funds are sent to a third-party provider's temporary deposit address and released to the recipient after the provider completes the swap.",
		"Refund rules, KYC requirements, supported regions and limits vary by provider. Review the provider terms before sending funds.",
		"Send only the exact asset, network and amount shown in the deposit instructions. Sending a different asset or network can result in permanent loss.",
	}
}

// FetchQuotes queries every provider concurrently and returns normalized,
// best-output-first quotes plus provider warnings.
func FetchQuotes(ctx context.Context, providers []Provider, req ResolvedRequest) ([]Quote, []string) {
	if len(providers) == 0 {
		return []Quote{}, nil
	}
	type result struct {
		quote    *Quote
		warnings []string
		err      error
		name     string
	}
	results := make([]result, len(providers))
	var wg sync.WaitGroup
	for i, provider := range providers {
		wg.Add(1)
		go func(index int, p Provider) {
			defer wg.Done()
			name := p.Name()
			raw, err := p.Quote(ctx, providerQuoteRequest(req))
			if err != nil {
				results[index] = result{err: err, name: name}
				return
			}
			quote, normalizeErr := normalizeQuote(name, req, raw)
			if normalizeErr != nil {
				results[index] = result{err: normalizeErr, name: name, warnings: raw.Warnings}
				return
			}
			results[index] = result{quote: &quote, warnings: raw.Warnings, name: name}
		}(i, provider)
	}
	wg.Wait()

	quotes := make([]Quote, 0, len(results))
	warnings := make([]string, 0, len(results))
	for _, res := range results {
		if res.err != nil {
			warnings = append(warnings, fmt.Sprintf("direct provider %s unavailable: %v", res.name, res.err))
			continue
		}
		if res.quote != nil {
			quotes = append(quotes, *res.quote)
		}
		warnings = appendUniqueStrings(warnings, res.warnings...)
	}
	SortQuotes(quotes)
	return quotes, warnings
}

// SortQuotes orders quotes by executable status, output amount, ETA and name.
func SortQuotes(quotes []Quote) {
	sort.SliceStable(quotes, func(i, j int) bool {
		if quotes[i].Executable != quotes[j].Executable {
			return quotes[i].Executable
		}
		if cmp, err := pricing.Compare(quotes[i].AmountOut, quotes[j].AmountOut); err == nil && cmp != 0 {
			return cmp > 0
		}
		etaI, etaJ := quotes[i].ETA, quotes[j].ETA
		if etaI != etaJ {
			if etaI <= 0 {
				return false
			}
			if etaJ <= 0 {
				return true
			}
			return etaI < etaJ
		}
		return quotes[i].Provider < quotes[j].Provider
	})
}

// BestQuote returns the best executable quote, if any.
func BestQuote(quotes []Quote) *Quote {
	if len(quotes) == 0 {
		return nil
	}
	sorted := append([]Quote(nil), quotes...)
	SortQuotes(sorted)
	if !sorted[0].Executable {
		return nil
	}
	best := sorted[0]
	return &best
}

// ValidateAmount checks the requested amount against provider minimum and
// maximum limits when present.
func ValidateAmount(quote Quote, amount, symbol string) error {
	unit := strings.TrimSpace(symbol)
	if unit != "" {
		unit = " " + unit
	}
	if quote.MinAmount != "" {
		if cmp, err := pricing.Compare(amount, quote.MinAmount); err == nil && cmp < 0 {
			return fmt.Errorf("%w: %s%s", ErrAmountBelowMinimum, quote.MinAmount, unit)
		}
	}
	if quote.MaxAmount != "" {
		if cmp, err := pricing.Compare(amount, quote.MaxAmount); err == nil && cmp > 0 {
			return fmt.Errorf("%w: %s%s", ErrAmountAboveMaximum, quote.MaxAmount, unit)
		}
	}
	return nil
}

func providerQuoteRequest(req ResolvedRequest) QuoteRequest {
	return QuoteRequest{
		FromChainID: req.FromChain.ID,
		ToChainID:   req.ToChain.ID,
		FromToken:   req.FromToken.Address,
		ToToken:     req.ToToken.Address,
		FromSymbol:  req.FromToken.Symbol,
		ToSymbol:    req.ToToken.Symbol,
		FromNetwork: req.FromChain.ShortName,
		ToNetwork:   req.ToChain.ShortName,
		Amount:      req.Amount,
		Recipient:   req.Recipient,
		RefundTo:    req.RefundTo,
	}
}

func normalizeQuote(providerName string, req ResolvedRequest, raw ProviderQuote) (Quote, error) {
	amountIn := strings.TrimSpace(raw.AmountIn)
	if amountIn == "" {
		amountIn = req.Amount
	}
	normalizedIn, err := pricing.ValidatePositive(amountIn)
	if err != nil {
		return Quote{}, fmt.Errorf("invalid amount_in %q: %w", raw.AmountIn, err)
	}
	if strings.TrimSpace(raw.AmountOut) == "" {
		return Quote{}, fmt.Errorf("provider returned an empty amount_out")
	}
	normalizedOut, err := pricing.ValidatePositive(raw.AmountOut)
	if err != nil {
		return Quote{}, fmt.Errorf("invalid amount_out %q: %w", raw.AmountOut, err)
	}

	quote := Quote{
		Provider:      strings.ToLower(strings.TrimSpace(providerName)),
		ProviderType:  providerTypeDirect,
		QuoteID:       strings.TrimSpace(raw.QuoteID),
		Executable:    !raw.QuoteOnly,
		ExecutionMode: models.ExecutionModeDirect,
		Fixed:         raw.Fixed,
		FromChainID:   req.FromChain.ID,
		ToChainID:     req.ToChain.ID,
		FromToken:     tokenRef(req.FromToken),
		ToToken:       tokenRef(req.ToToken),
		AmountIn:      normalizedIn,
		AmountOut:     normalizedOut,
		AmountOutUSD:  normalizeOptionalDecimal(raw.AmountOutUSD),
		MinAmount:     normalizeOptionalDecimal(raw.MinAmount),
		MaxAmount:     normalizeOptionalDecimal(raw.MaxAmount),
		ETA:           raw.ETA,
		ExpiresAt:     raw.ExpiresAt,
		KycRating:     strings.TrimSpace(raw.KycRating),
		KycRequired:   raw.KycRequired,
		Custodial:     true,
		RefundPolicy:  strings.TrimSpace(raw.RefundPolicy),
		TermsURL:      strings.TrimSpace(raw.TermsURL),
		Risk:          quoteRisk(raw),
		Warnings:      append([]string(nil), raw.Warnings...),
	}
	if raw.QuoteOnly {
		quote.ExecutionMode = models.ExecutionModeIndicative
	}
	quote.Rate = normalizeOptionalDecimal(raw.Rate)
	if quote.Rate == "" {
		quote.Rate = computeRate(normalizedIn, normalizedOut)
	}
	return quote, nil
}

func quoteRisk(raw ProviderQuote) models.RiskAssessment {
	risk := models.RiskAssessment{
		Level: "medium",
		Flags: []string{"third_party_custody", "non_atomic"},
	}
	if raw.KycRequired != nil && *raw.KycRequired {
		risk.Flags = append(risk.Flags, "kyc_required")
	}
	if strings.EqualFold(strings.TrimSpace(raw.KycRating), "high") {
		risk.Flags = append(risk.Flags, "high_kyc")
	}
	if !raw.Fixed {
		risk.Flags = append(risk.Flags, "floating_rate")
	}
	return risk
}

func tokenRef(token tokens.Token) models.TokenRef {
	return models.TokenRef{
		ChainID:  token.ChainID,
		Address:  token.Address,
		Symbol:   token.Symbol,
		Name:     token.Name,
		Decimals: token.Decimals,
	}
}

func normalizeOptionalDecimal(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	normalized, err := pricing.NormalizeDecimalString(raw)
	if err != nil {
		return raw
	}
	return normalized
}

func computeRate(amountIn, amountOut string) string {
	inRat, ok := new(big.Rat).SetString(strings.TrimSpace(amountIn))
	if !ok || inRat.Sign() <= 0 {
		return ""
	}
	outRat, ok := new(big.Rat).SetString(strings.TrimSpace(amountOut))
	if !ok {
		return ""
	}
	rate := new(big.Rat).Quo(outRat, inRat)
	formatted := rate.FloatString(8)
	if normalized, err := pricing.NormalizeDecimalString(formatted); err == nil {
		return normalized
	}
	return formatted
}

func appendUniqueStrings(existing []string, values ...string) []string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		dup := false
		for _, current := range existing {
			if current == value {
				dup = true
				break
			}
		}
		if !dup {
			existing = append(existing, value)
		}
	}
	return existing
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func pickPositiveAmount(values ...string) string {
	for _, value := range values {
		if normalized, err := pricing.ValidatePositive(value); err == nil {
			return normalized
		}
	}
	return ""
}
