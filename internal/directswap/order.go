package directswap

import (
	"fmt"
	"strings"
	"time"

	"github.com/lfaoro/swap/internal/models"
)

const (
	// StatusAwaitingDeposit means the order exists and the user must send funds.
	StatusAwaitingDeposit = "awaiting_deposit"
	// StatusConfirming means the deposit was detected and is confirming.
	StatusConfirming = "confirming"
	// StatusProcessing means the provider is exchanging the asset.
	StatusProcessing = "processing"
	// StatusSending means the provider is sending the output asset.
	StatusSending = "sending"
	// StatusCompleted means the output was sent to the recipient.
	StatusCompleted = "completed"
	// StatusFailed means the order failed and may require a refund or support.
	StatusFailed = "failed"
	// StatusExpired means the deposit window elapsed before funds arrived.
	StatusExpired = "expired"
	// StatusRefunded means the provider refunded the deposit.
	StatusRefunded = "refunded"
)

// DepositInstructions tells the user where and how much to send. Direct
// transfer orders are custodial: the address belongs to the provider and the
// provider forwards the converted asset to the recipient.
type DepositInstructions struct {
	Address      string `json:"address"`
	Memo         string `json:"memo,omitempty"`
	MemoRequired bool   `json:"memo_required,omitempty"`
	Amount       string `json:"amount"`
	Asset        string `json:"asset,omitempty"`
	Network      string `json:"network,omitempty"`
}

// Order is a stored direct-transfer order.
type Order struct {
	ID              string              `json:"id"`
	Provider        string              `json:"provider"`
	ProviderOrderID string              `json:"provider_order_id,omitempty"`
	IdempotencyKey  string              `json:"idempotency_key,omitempty"`
	Status          string              `json:"status"`
	FromChainID     string              `json:"from_chain_id"`
	ToChainID       string              `json:"to_chain_id"`
	FromToken       models.TokenRef     `json:"from_token"`
	ToToken         models.TokenRef     `json:"to_token"`
	AmountIn        string              `json:"amount_in"`
	AmountOut       string              `json:"amount_out"`
	QuotedAmountOut string              `json:"quoted_amount_out,omitempty"`
	AmountOutUSD    string              `json:"amount_out_usd,omitempty"`
	Rate            string              `json:"rate,omitempty"`
	Recipient       string              `json:"recipient"`
	RefundTo        string              `json:"refund_to,omitempty"`
	Deposit         DepositInstructions `json:"deposit"`
	ETA             int                 `json:"eta_seconds,omitempty"`
	KycRating       string              `json:"kyc_rating,omitempty"`
	KycRequired     *bool               `json:"kyc_required,omitempty"`
	Custodial       bool                `json:"custodial"`
	RefundPolicy    string              `json:"refund_policy,omitempty"`
	TermsURL        string              `json:"terms_url,omitempty"`
	PayoutTXHash    string              `json:"payout_tx_hash,omitempty"`
	RefundTXHash    string              `json:"refund_tx_hash,omitempty"`
	FailureReason   string              `json:"failure_reason,omitempty"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
	ExpiresAt       *time.Time          `json:"expires_at,omitempty"`
	LastCheckedAt   *time.Time          `json:"last_checked_at,omitempty"`
	LastError       string              `json:"last_error,omitempty"`
}

// NormalizeStatus maps provider-specific status strings onto the canonical
// order status set.
func NormalizeStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "waiting", "awaiting", "awaiting_deposit", "pending", "created", "new", "waiting_for_deposit":
		return StatusAwaitingDeposit
	case "deposited", "confirming", "confirmations", "pending_confirmation", "waiting_confirmation", "confirming_deposit":
		return StatusConfirming
	case "exchanging", "processing", "exchanging_funds", "converting", "swapping":
		return StatusProcessing
	case "sending", "payout", "withdrawing", "sending_funds", "sending_to_recipient":
		return StatusSending
	case "completed", "finished", "done", "success", "successful", "complete":
		return StatusCompleted
	case "failed", "error", "rejected", "canceled", "cancelled", "overdue":
		return StatusFailed
	case "expired", "timeout", "timed_out":
		return StatusExpired
	case "refunded", "refund", "refunding", "refund_completed":
		return StatusRefunded
	default:
		return strings.ToLower(strings.TrimSpace(raw))
	}
}

// IsTerminal reports whether a status will not change again.
func IsTerminal(status string) bool {
	switch NormalizeStatus(status) {
	case StatusCompleted, StatusFailed, StatusExpired, StatusRefunded:
		return true
	default:
		return false
	}
}

// ApplyExpiry marks an order expired when its deposit window elapsed while it
// was still awaiting a deposit.
func ApplyExpiry(order *Order, now time.Time) {
	if order == nil || order.ExpiresAt == nil || order.ExpiresAt.IsZero() {
		return
	}
	if order.Status != StatusAwaitingDeposit {
		return
	}
	if now.After(*order.ExpiresAt) {
		order.Status = StatusExpired
	}
}

// BuildOrder builds a stored order from a provider-created deposit order.
func BuildOrder(req ResolvedRequest, quote Quote, provider ProviderOrder, now time.Time) (Order, error) {
	depositAddress := strings.TrimSpace(provider.DepositAddress)
	if depositAddress == "" {
		return Order{}, fmt.Errorf("provider %s did not return a deposit address", quote.Provider)
	}
	providerOrderID := strings.TrimSpace(provider.ProviderOrderID)
	if providerOrderID == "" {
		return Order{}, fmt.Errorf("provider %s did not return an order id", quote.Provider)
	}
	amountIn := pickPositiveAmount(provider.AmountIn, quote.AmountIn, req.Amount)
	amountOut := pickPositiveAmount(provider.AmountOut, quote.AmountOut)
	if amountIn == "" || amountOut == "" {
		return Order{}, fmt.Errorf("provider %s returned invalid order amounts", quote.Provider)
	}
	rate := normalizeOptionalDecimal(provider.Rate)
	if rate == "" {
		rate = normalizeOptionalDecimal(quote.Rate)
	}
	if rate == "" {
		rate = computeRate(amountIn, amountOut)
	}
	eta := provider.ETA
	if eta <= 0 {
		eta = quote.ETA
	}
	kycRating := firstNonEmpty(provider.KycRating, quote.KycRating)
	kycRequired := provider.KycRequired
	if kycRequired == nil {
		kycRequired = quote.KycRequired
	}
	expires := provider.ExpiresAt
	if expires == nil {
		expires = quote.ExpiresAt
	}
	status := NormalizeStatus(provider.Status)
	if status == "" {
		status = StatusAwaitingDeposit
	}

	order := Order{
		Provider:        strings.ToLower(strings.TrimSpace(quote.Provider)),
		ProviderOrderID: providerOrderID,
		Status:          status,
		FromChainID:     req.FromChain.ID,
		ToChainID:       req.ToChain.ID,
		FromToken:       tokenRef(req.FromToken),
		ToToken:         tokenRef(req.ToToken),
		AmountIn:        amountIn,
		AmountOut:       amountOut,
		QuotedAmountOut: normalizeOptionalDecimal(quote.AmountOut),
		AmountOutUSD:    firstNonEmpty(normalizeOptionalDecimal(provider.AmountOutUSD), normalizeOptionalDecimal(quote.AmountOutUSD)),
		Rate:            rate,
		Recipient:       strings.TrimSpace(req.Recipient),
		RefundTo:        strings.TrimSpace(req.RefundTo),
		Deposit: DepositInstructions{
			Address:      depositAddress,
			Memo:         strings.TrimSpace(provider.DepositMemo),
			MemoRequired: provider.DepositMemoRequired,
			Amount:       amountIn,
			Asset:        req.FromToken.Symbol,
			Network:      req.FromChain.Name,
		},
		ETA:           eta,
		KycRating:     kycRating,
		KycRequired:   kycRequired,
		Custodial:     true,
		RefundPolicy:  firstNonEmpty(provider.RefundPolicy, quote.RefundPolicy),
		TermsURL:      firstNonEmpty(provider.TermsURL, quote.TermsURL),
		PayoutTXHash:  strings.TrimSpace(provider.PayoutTXHash),
		RefundTXHash:  strings.TrimSpace(provider.RefundTXHash),
		FailureReason: strings.TrimSpace(provider.FailureReason),
		CreatedAt:     now,
		UpdatedAt:     now,
		ExpiresAt:     expires,
	}
	ApplyExpiry(&order, now)
	return order, nil
}

// ApplyProviderStatus merges a provider status update into a stored order.
func ApplyProviderStatus(order *Order, update ProviderOrder, now time.Time) {
	if order == nil {
		return
	}
	if id := strings.TrimSpace(update.ProviderOrderID); id != "" {
		order.ProviderOrderID = id
	}
	if status := strings.TrimSpace(update.Status); status != "" {
		order.Status = NormalizeStatus(status)
	}
	if normalized := pickPositiveAmount(update.AmountIn); normalized != "" {
		order.AmountIn = normalized
		order.Deposit.Amount = normalized
	}
	if normalized := pickPositiveAmount(update.AmountOut); normalized != "" {
		if order.AmountOut != normalized {
			order.AmountOut = normalized
			if rate := normalizeOptionalDecimal(update.Rate); rate != "" {
				order.Rate = rate
			} else {
				order.Rate = computeRate(order.AmountIn, order.AmountOut)
			}
		}
	}
	if usd := normalizeOptionalDecimal(update.AmountOutUSD); usd != "" {
		order.AmountOutUSD = usd
	}
	if rate := normalizeOptionalDecimal(update.Rate); rate != "" {
		order.Rate = rate
	}
	if update.ETA > 0 {
		order.ETA = update.ETA
	}
	if hash := strings.TrimSpace(update.PayoutTXHash); hash != "" {
		order.PayoutTXHash = hash
	}
	if hash := strings.TrimSpace(update.RefundTXHash); hash != "" {
		order.RefundTXHash = hash
	}
	if reason := strings.TrimSpace(update.FailureReason); reason != "" {
		order.FailureReason = reason
	}
	if update.ExpiresAt != nil && !update.ExpiresAt.IsZero() {
		order.ExpiresAt = update.ExpiresAt
	}
	ApplyExpiry(order, now)
}
