package routeplan

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"

	"github.com/lfaoro/swap/internal/chains"
	"github.com/lfaoro/swap/internal/models"
	"github.com/lfaoro/swap/internal/pricing"
	"github.com/lfaoro/swap/internal/routing"
	"github.com/lfaoro/swap/internal/tokens"
)

const (
	// DefaultMaxCandidates is the default number of automatic intermediate hubs
	// evaluated in a multi-hop plan.
	DefaultMaxCandidates = 4
	// MaxCandidatesLimit caps the number of automatic intermediate hubs.
	MaxCandidatesLimit = 8
	// MaxHubs is the maximum number of explicit intermediate tokens in a via
	// list.
	MaxHubs = 2
	// AutoMaxHops is the number of swap legs evaluated in automatic mode.
	AutoMaxHops = 2

	// RecommendMultiHop recommends executing the best multi-hop path.
	RecommendMultiHop = "multihop"
)

var (
	// ErrTooManyHubs is returned when a via list exceeds MaxHubs.
	ErrTooManyHubs = errors.New("too many intermediate hubs")
	// ErrInvalidHub is returned when an intermediate hub cannot be resolved or
	// duplicates an endpoint or another hub.
	ErrInvalidHub = errors.New("invalid intermediate hub")
	// ErrInvalidMaxCandidates is returned when max_candidates is out of range.
	ErrInvalidMaxCandidates = errors.New("invalid max_candidates")
)

// Hub identifies an intermediate asset candidate for multi-hop routing.
type Hub struct {
	ChainID string `json:"chain_id"`
	Token   string `json:"token"`
}

// MultiHopInput bundles a resolved quote request with its chain and token
// metadata.
type MultiHopInput struct {
	Request   models.QuoteRequest
	FromChain chains.Chain
	ToChain   chains.Chain
	FromToken tokens.Token
	ToToken   tokens.Token
}

// MultiHopOptions configures multi-hop planning.
type MultiHopOptions struct {
	// Via lists explicit, ordered intermediate tokens. When set, automatic hub
	// selection is skipped and MaxCandidates is ignored.
	Via           []Hub
	MaxCandidates int
	Strategy      routing.Strategy
	Scores        map[string]float64
	// IDPrefix, when set, rewrites quote ids of the direct and hop quotes so
	// cached hops remain uniquely addressable for build binding.
	IDPrefix string
}

// HopPlan is one swap leg of a multi-hop path.
type HopPlan struct {
	Index int `json:"index"`
	// FromToken and ToToken describe the hop endpoints.
	FromToken models.TokenRef `json:"from_token"`
	ToToken   models.TokenRef `json:"to_token"`
	QuoteSummary
	Error string `json:"error,omitempty"`
}

// MultiHopPath is one candidate route through a fixed list of intermediates.
type MultiHopPath struct {
	Index                int                   `json:"index"`
	IntermediateTokens   []models.TokenRef     `json:"intermediate_tokens,omitempty"`
	Hops                 []HopPlan             `json:"hops"`
	Feasible             bool                  `json:"feasible"`
	AmountOut            string                `json:"amount_out,omitempty"`
	AmountOutUSD         string                `json:"amount_out_usd,omitempty"`
	TotalETASeconds      int                   `json:"total_eta_seconds,omitempty"`
	ImprovementAmountOut string                `json:"improvement_amount_out,omitempty"`
	ImprovementPercent   string                `json:"improvement_percent,omitempty"`
	Risk                 models.RiskAssessment `json:"risk"`
	Error                string                `json:"error,omitempty"`
}

// MultiHopPlan is the result of planning multi-hop routes.
type MultiHopPlan struct {
	AmountIn             string         `json:"amount_in"`
	Strategy             string         `json:"strategy"`
	MaxHops              int            `json:"max_hops"`
	Atomic               bool           `json:"atomic"`
	Recommended          string         `json:"recommended"`
	Reason               string         `json:"reason,omitempty"`
	Direct               *QuoteSummary  `json:"direct,omitempty"`
	Paths                []MultiHopPath `json:"paths"`
	BestPathIndex        *int           `json:"best_path_index,omitempty"`
	ImprovementAmountOut string         `json:"improvement_amount_out,omitempty"`
	ImprovementPercent   string         `json:"improvement_percent,omitempty"`
	Warnings             []string       `json:"warnings,omitempty"`
}

var localHubSymbols = []string{"USDC", "USDT", "DAI", "USDC.e"}

var globalHubSpecs = []Hub{
	{ChainID: "ethereum", Token: "USDC"},
	{ChainID: "ethereum", Token: "USDT"},
	{ChainID: "solana", Token: "USDC"},
	{ChainID: "solana", Token: "USDT"},
	{ChainID: "base", Token: "USDC"},
	{ChainID: "arbitrum", Token: "USDC"},
	{ChainID: "tron", Token: "USDT"},
	{ChainID: "bitcoin", Token: "BTC"},
	{ChainID: "ethereum", Token: "ETH"},
	{ChainID: "ethereum", Token: "WBTC"},
	{ChainID: "bsc", Token: "USDT"},
	{ChainID: "polygon", Token: "USDC"},
	{ChainID: "solana", Token: "SOL"},
	{ChainID: "arbitrum", Token: "USDT"},
}

// ResolveHubs resolves an explicit ordered via list into tokens.
func ResolveHubs(via []Hub) ([]tokens.Token, error) {
	if len(via) > MaxHubs {
		return nil, fmt.Errorf("%w: at most %d intermediate hubs are supported", ErrTooManyHubs, MaxHubs)
	}
	out := make([]tokens.Token, 0, len(via))
	for _, hub := range via {
		chainID := strings.TrimSpace(hub.ChainID)
		tokenID := strings.TrimSpace(hub.Token)
		if chainID == "" || tokenID == "" {
			return nil, fmt.Errorf("%w: chain_id and token are required", ErrInvalidHub)
		}
		chain, ok := chains.Resolve(chainID)
		if !ok {
			return nil, fmt.Errorf("%w: unsupported chain %q", ErrInvalidHub, chainID)
		}
		token, ok := tokens.Find(chain.ID, tokenID)
		if !ok {
			return nil, fmt.Errorf("%w: unsupported token %q on chain %s", ErrInvalidHub, tokenID, chain.ID)
		}
		out = append(out, token)
	}
	return out, nil
}

// PlanMultiHop evaluates the best direct quote against candidate multi-hop
// paths. Automatic mode tries single-intermediate paths through curated hub
// assets; an explicit via list builds one ordered path with up to two
// intermediates. Hop quotes are non-atomic: every hop is a separate swap.
func PlanMultiHop(ctx context.Context, input MultiHopInput, opts MultiHopOptions, fetch FetchFunc) (MultiHopPlan, error) {
	if fetch == nil {
		return MultiHopPlan{}, fmt.Errorf("quote fetcher is required")
	}
	req := input.Request
	amount, err := pricing.ValidatePositive(req.Amount)
	if err != nil {
		return MultiHopPlan{}, fmt.Errorf("amount must be a positive decimal number")
	}
	maxCandidates := opts.MaxCandidates
	if maxCandidates == 0 {
		maxCandidates = DefaultMaxCandidates
	}
	if maxCandidates < 1 || maxCandidates > MaxCandidatesLimit {
		return MultiHopPlan{}, fmt.Errorf("%w: must be between 1 and %d", ErrInvalidMaxCandidates, MaxCandidatesLimit)
	}
	strategy := opts.Strategy
	if strategy == "" {
		strategy = routing.BestOutput
	}

	var paths [][]tokens.Token
	maxHops := AutoMaxHops
	if len(opts.Via) > 0 {
		hubs, err := ResolveHubs(opts.Via)
		if err != nil {
			return MultiHopPlan{}, err
		}
		if err := validateHubs(hubs, input.FromToken, input.ToToken); err != nil {
			return MultiHopPlan{}, err
		}
		paths = [][]tokens.Token{hubs}
		maxHops = len(hubs) + 1
	} else {
		for _, hub := range autoHubCandidates(input, maxCandidates) {
			paths = append(paths, []tokens.Token{hub})
		}
	}

	type pathResult struct {
		path     MultiHopPath
		warnings []string
	}
	results := make([]pathResult, len(paths))
	var (
		directQuotes   []models.Quote
		directWarnings []string
		directErr      error
		wg             sync.WaitGroup
	)
	for i, via := range paths {
		wg.Add(1)
		go func(index int, intermediates []tokens.Token) {
			defer wg.Done()
			path, warnings := evaluateMultiHopPath(ctx, index, intermediates, input, amount, strategy, opts.Scores, opts.IDPrefix, fetch)
			results[index] = pathResult{path: path, warnings: warnings}
		}(i, via)
	}
	directReq := buildHopRequest(input, input.FromChain, input.ToChain, input.FromToken, input.ToToken, amount)
	wg.Add(1)
	go func() {
		defer wg.Done()
		directQuotes, directWarnings, directErr = fetch(ctx, directReq)
	}()
	wg.Wait()

	plan := MultiHopPlan{
		AmountIn:    amount,
		Strategy:    strategy.String(),
		MaxHops:     maxHops,
		Atomic:      false,
		Recommended: RecommendNone,
		Paths:       make([]MultiHopPath, 0, len(results)),
	}
	warnings := make([]string, 0, 8)
	appendWarnings := func(values ...string) {
		warnings = appendUniqueWarnings(warnings, values...)
	}

	appendWarnings(directWarnings...)
	if directErr != nil {
		appendWarnings(fmt.Sprintf("direct quote unavailable: %v", directErr))
	} else if best := bestExecutable(directQuotes, strategy, opts.Scores); best != nil {
		quote := *best
		if opts.IDPrefix != "" {
			quote.ID = opts.IDPrefix + "-direct"
		}
		summary := summarize(quote)
		plan.Direct = &summary
	} else {
		appendWarnings("direct quote unavailable: no executable quote")
	}

	infeasible := 0
	for i := range results {
		path := results[i].path
		plan.Paths = append(plan.Paths, path)
		if path.Feasible {
			appendWarnings(results[i].warnings...)
		} else {
			infeasible++
		}
	}
	if len(paths) == 0 {
		appendWarnings("no intermediate hubs available for this pair; pass via to specify intermediates explicitly")
	} else if infeasible > 0 {
		appendWarnings(fmt.Sprintf("%d of %d candidate multi-hop paths were not executable", infeasible, len(paths)))
	}

	if plan.Direct != nil {
		for i := range plan.Paths {
			if !plan.Paths[i].Feasible || plan.Paths[i].AmountOut == "" {
				continue
			}
			if diff, pct := improvement(plan.Direct.AmountOut, plan.Paths[i].AmountOut); diff != "" {
				plan.Paths[i].ImprovementAmountOut = diff
				plan.Paths[i].ImprovementPercent = pct
			}
		}
	}

	bestIdx := -1
	for i := range plan.Paths {
		if !plan.Paths[i].Feasible {
			continue
		}
		if bestIdx < 0 || pathBetter(plan.Paths[i], plan.Paths[bestIdx], strategy) {
			bestIdx = i
		}
	}
	var best *MultiHopPath
	if bestIdx >= 0 {
		best = &plan.Paths[bestIdx]
		index := best.Index
		plan.BestPathIndex = &index
	}

	if len(paths) > 0 {
		appendWarnings(
			"Multi-hop routes are non-atomic: each hop is a separate swap that must be signed or sent individually, and intermediate assets are held in your wallet between hops.",
			"Amounts after the first hop are based on quoted outputs; re-quote each hop with the actual amount received before executing.",
		)
	}

	decideMultiHopRecommendation(&plan, strategy, best, input.ToToken.Symbol)
	if len(warnings) > 0 {
		plan.Warnings = warnings
	}
	return plan, nil
}

func validateHubs(hubs []tokens.Token, fromToken, toToken tokens.Token) error {
	seen := map[string]bool{}
	for _, hub := range hubs {
		key := tokenKey(hub)
		if key == tokenKey(fromToken) || key == tokenKey(toToken) {
			return fmt.Errorf("%w: intermediate token %s on chain %s must differ from the source and destination tokens", ErrInvalidHub, hub.Symbol, hub.ChainID)
		}
		if seen[key] {
			return fmt.Errorf("%w: duplicate intermediate token %s on chain %s", ErrInvalidHub, hub.Symbol, hub.ChainID)
		}
		seen[key] = true
	}
	return nil
}

func tokenKey(token tokens.Token) string {
	return strings.ToLower(token.ChainID + "|" + token.Address)
}

func tokenIdentifier(token tokens.Token) string {
	if strings.TrimSpace(token.Address) != "" {
		return token.Address
	}
	return token.Symbol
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

func localHubs(chain chains.Chain, fromToken, toToken tokens.Token) []tokens.Token {
	symbols := make([]string, 0, len(localHubSymbols)+5)
	symbols = append(symbols, localHubSymbols...)
	if chain.NativeSymbol != "" {
		symbols = append(symbols, chain.NativeSymbol)
	}
	symbols = append(symbols, "WBTC", "cbBTC", "BTCB")

	fromKey := tokenKey(fromToken)
	toKey := tokenKey(toToken)
	seen := map[string]bool{}
	var out []tokens.Token
	for _, symbol := range symbols {
		token, ok := tokens.Find(chain.ID, symbol)
		if !ok {
			continue
		}
		key := tokenKey(token)
		if key == fromKey || key == toKey || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, token)
	}
	return out
}

func autoHubCandidates(input MultiHopInput, max int) []tokens.Token {
	if max <= 0 {
		return nil
	}
	if input.FromChain.ID == input.ToChain.ID {
		candidates := localHubs(input.FromChain, input.FromToken, input.ToToken)
		if len(candidates) > max {
			candidates = candidates[:max]
		}
		return candidates
	}

	fromKey := tokenKey(input.FromToken)
	toKey := tokenKey(input.ToToken)
	seen := map[string]bool{}
	out := make([]tokens.Token, 0, max)
	add := func(token tokens.Token) {
		if len(out) >= max {
			return
		}
		key := tokenKey(token)
		if key == fromKey || key == toKey || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, token)
	}

	for _, token := range localHubs(input.ToChain, input.FromToken, input.ToToken) {
		add(token)
	}
	for _, token := range localHubs(input.FromChain, input.FromToken, input.ToToken) {
		add(token)
	}
	for _, spec := range globalHubSpecs {
		if len(out) >= max {
			break
		}
		chain, ok := chains.Resolve(spec.ChainID)
		if !ok {
			continue
		}
		token, ok := tokens.Find(chain.ID, spec.Token)
		if !ok {
			continue
		}
		add(token)
	}
	return out
}

func buildHopRequest(input MultiHopInput, fromChain, toChain chains.Chain, fromToken, toToken tokens.Token, amount string) models.QuoteRequest {
	base := input.Request
	req := models.QuoteRequest{
		FromChainID:   fromChain.ID,
		ToChainID:     toChain.ID,
		FromToken:     tokenIdentifier(fromToken),
		ToToken:       tokenIdentifier(toToken),
		Amount:        amount,
		Side:          models.SideExactIn,
		Slippage:      base.Slippage,
		IntegratorFee: base.IntegratorFee,
		Strategy:      base.Strategy,
	}
	if base.Sender != "" && fromChain.Family == input.FromChain.Family {
		req.Sender = base.Sender
	}
	if base.Recipient != "" && toChain.Family == input.ToChain.Family {
		req.Recipient = base.Recipient
	}
	return req
}

func evaluateMultiHopPath(
	ctx context.Context,
	index int,
	intermediates []tokens.Token,
	input MultiHopInput,
	amount string,
	strategy routing.Strategy,
	scores map[string]float64,
	idPrefix string,
	fetch FetchFunc,
) (MultiHopPath, []string) {
	path := MultiHopPath{
		Index: index,
		Hops:  make([]HopPlan, 0, len(intermediates)+1),
		Risk:  models.RiskAssessment{Level: "low"},
	}
	for _, token := range intermediates {
		path.IntermediateTokens = append(path.IntermediateTokens, tokenRef(token))
	}

	routeTokens := make([]tokens.Token, 0, len(intermediates)+1)
	routeTokens = append(routeTokens, intermediates...)
	routeTokens = append(routeTokens, input.ToToken)

	currentToken := input.FromToken
	currentAmount := amount
	var warnings []string
	for hopIndex, nextToken := range routeTokens {
		hop := HopPlan{
			Index:     hopIndex,
			FromToken: tokenRef(currentToken),
			ToToken:   tokenRef(nextToken),
			QuoteSummary: QuoteSummary{
				AmountIn: currentAmount,
			},
		}
		fromChain, okFrom := chains.ByID(currentToken.ChainID)
		toChain, okTo := chains.ByID(nextToken.ChainID)
		if !okFrom || !okTo {
			hop.Error = "unsupported chain in hop"
			path.Hops = append(path.Hops, hop)
			path.Error = fmt.Sprintf("hop %d: unsupported chain", hopIndex+1)
			return path, warnings
		}
		hopReq := buildHopRequest(input, fromChain, toChain, currentToken, nextToken, currentAmount)
		quotes, hopWarnings, err := fetch(ctx, hopReq)
		warnings = appendUniqueWarnings(warnings, hopWarnings...)
		if err != nil {
			hop.Error = err.Error()
			path.Hops = append(path.Hops, hop)
			path.Error = fmt.Sprintf("hop %d unavailable: %v", hopIndex+1, err)
			return path, warnings
		}
		best := bestExecutable(quotes, strategy, scores)
		if best == nil {
			hop.Error = "no executable quote available"
			path.Hops = append(path.Hops, hop)
			path.Error = fmt.Sprintf("hop %d has no executable quote", hopIndex+1)
			return path, warnings
		}
		quote := *best
		if idPrefix != "" {
			quote.ID = fmt.Sprintf("%s-p%d-h%d", idPrefix, index, hopIndex+1)
		}
		hop.QuoteSummary = summarize(quote)
		path.Hops = append(path.Hops, hop)
		currentAmount = quote.AmountOut
		currentToken = nextToken
	}

	last := path.Hops[len(path.Hops)-1]
	path.Feasible = true
	path.AmountOut = last.AmountOut
	path.AmountOutUSD = last.AmountOutUSD
	path.Risk = aggregatePathRisk(path.Hops)
	for _, hop := range path.Hops {
		path.TotalETASeconds += hop.ETASeconds
	}
	return path, warnings
}

func aggregatePathRisk(hops []HopPlan) models.RiskAssessment {
	result := models.RiskAssessment{Level: "low"}
	for _, hop := range hops {
		if hop.Quote == nil {
			continue
		}
		level := normalizeRiskLevel(hop.Risk.Level)
		if riskLevelRank(level) > riskLevelRank(result.Level) {
			result.Level = level
		}
		for _, flag := range hop.Risk.Flags {
			result.Flags = appendUniqueFlag(result.Flags, flag)
		}
	}
	result.Flags = appendUniqueFlag(result.Flags, "multi_hop")
	result.Flags = appendUniqueFlag(result.Flags, "non_atomic")
	return result
}

func appendUniqueFlag(flags []string, flag string) []string {
	flag = strings.TrimSpace(flag)
	if flag == "" {
		return flags
	}
	for _, existing := range flags {
		if existing == flag {
			return flags
		}
	}
	return append(flags, flag)
}

func normalizeRiskLevel(level string) string {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "low", "medium", "high":
		return strings.ToLower(strings.TrimSpace(level))
	default:
		return "low"
	}
}

func riskLevelRank(level string) int {
	switch normalizeRiskLevel(level) {
	case "high":
		return 3
	case "medium":
		return 2
	default:
		return 1
	}
}

func pathBetter(a, b MultiHopPath, strategy routing.Strategy) bool {
	switch strategy {
	case routing.Fastest:
		if cmp := comparePathETA(a.TotalETASeconds, b.TotalETASeconds); cmp != 0 {
			return cmp < 0
		}
		return comparePathOutput(a, b) > 0
	case routing.LowestRisk:
		if rankA, rankB := riskLevelRank(a.Risk.Level), riskLevelRank(b.Risk.Level); rankA != rankB {
			return rankA < rankB
		}
		if len(a.Risk.Flags) != len(b.Risk.Flags) {
			return len(a.Risk.Flags) < len(b.Risk.Flags)
		}
		if cmp := comparePathOutput(a, b); cmp != 0 {
			return cmp > 0
		}
		return comparePathETA(a.TotalETASeconds, b.TotalETASeconds) < 0
	case routing.FewestSteps:
		if len(a.Hops) != len(b.Hops) {
			return len(a.Hops) < len(b.Hops)
		}
		if cmp := comparePathOutput(a, b); cmp != 0 {
			return cmp > 0
		}
		return comparePathETA(a.TotalETASeconds, b.TotalETASeconds) < 0
	default:
		if cmp := comparePathOutput(a, b); cmp != 0 {
			return cmp > 0
		}
		if cmp := comparePathETA(a.TotalETASeconds, b.TotalETASeconds); cmp != 0 {
			return cmp < 0
		}
		return len(a.Hops) < len(b.Hops)
	}
}

func comparePathOutput(a, b MultiHopPath) int {
	cmp, err := pricing.Compare(a.AmountOut, b.AmountOut)
	if err != nil {
		return 0
	}
	return cmp
}

func comparePathETA(a, b int) int {
	// Unknown ETA sorts last.
	if a <= 0 {
		a = int(^uint(0) >> 1)
	}
	if b <= 0 {
		b = int(^uint(0) >> 1)
	}
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func decideMultiHopRecommendation(plan *MultiHopPlan, strategy routing.Strategy, best *MultiHopPath, toSymbol string) {
	direct := plan.Direct
	unit := strings.TrimSpace(toSymbol)
	if unit != "" {
		unit = " " + unit
	}
	switch {
	case best == nil && direct == nil:
		plan.Recommended = RecommendNone
		plan.Reason = "No executable direct or multi-hop route was found."
		return
	case best == nil:
		plan.Recommended = RecommendDirect
		plan.Reason = "No executable multi-hop path was found for the available hubs."
		return
	case direct == nil:
		plan.Recommended = RecommendMultiHop
		plan.Reason = fmt.Sprintf("Multi-hop via %s returns %s%s; no executable direct quote is available.", pathViaLabel(*best), best.AmountOut, unit)
		return
	}

	if diff, pct := improvement(direct.AmountOut, best.AmountOut); diff != "" {
		plan.ImprovementAmountOut = diff
		plan.ImprovementPercent = pct
	}

	label := pathViaLabel(*best)
	switch strategy {
	case routing.Fastest:
		if comparePathETA(best.TotalETASeconds, direct.ETASeconds) < 0 {
			plan.Recommended = RecommendMultiHop
			plan.Reason = fmt.Sprintf("Fastest multi-hop via %s arrives in %s vs %s for the direct route.", label, formatETA(best.TotalETASeconds), formatETA(direct.ETASeconds))
		} else {
			plan.Recommended = RecommendDirect
			plan.Reason = fmt.Sprintf("Direct route arrives in %s vs %s for the fastest multi-hop path via %s.", formatETA(direct.ETASeconds), formatETA(best.TotalETASeconds), label)
		}
	case routing.LowestRisk:
		bestRank, directRank := riskLevelRank(best.Risk.Level), riskLevelRank(direct.Risk.Level)
		outputWins, _, _ := amountDelta(direct.AmountOut, best.AmountOut)
		switch {
		case bestRank < directRank:
			plan.Recommended = RecommendMultiHop
			plan.Reason = fmt.Sprintf("Multi-hop via %s has a lower risk level (%s) than the direct route (%s).", label, best.Risk.Level, direct.Risk.Level)
		case bestRank > directRank:
			plan.Recommended = RecommendDirect
			plan.Reason = fmt.Sprintf("Direct route has a lower risk level (%s) than the multi-hop path via %s (%s).", direct.Risk.Level, label, best.Risk.Level)
		case outputWins:
			plan.Recommended = RecommendMultiHop
			plan.Reason = fmt.Sprintf("Multi-hop via %s matches the direct risk level and returns more output.", label)
		default:
			plan.Recommended = RecommendDirect
			plan.Reason = "Direct route matches the multi-hop risk level with fewer transactions."
		}
	default:
		wins, diff, pct := amountDelta(direct.AmountOut, best.AmountOut)
		switch {
		case wins:
			plan.Recommended = RecommendMultiHop
			plan.Reason = fmt.Sprintf("Multi-hop via %s returns %s%s more (+%s%%) than the best direct route.", label, diff, unit, pct)
		case diff != "":
			plan.Recommended = RecommendDirect
			plan.Reason = fmt.Sprintf("Best direct route returns %s%s more than the best multi-hop path via %s.", diff, unit, label)
		default:
			plan.Recommended = RecommendDirect
			plan.Reason = fmt.Sprintf("Direct route matches the best multi-hop path via %s with fewer transactions.", label)
		}
	}
}

// amountDelta compares other against base and returns whether other is larger
// along with the absolute difference and percentage change.
func amountDelta(base, other string) (bool, string, string) {
	baseRat, ok := new(big.Rat).SetString(strings.TrimSpace(base))
	if !ok || baseRat.Sign() <= 0 {
		return false, "", ""
	}
	otherRat, ok := new(big.Rat).SetString(strings.TrimSpace(other))
	if !ok {
		return false, "", ""
	}
	diff := new(big.Rat).Sub(otherRat, baseRat)
	wins := diff.Sign() > 0
	if diff.Sign() == 0 {
		return false, "", ""
	}
	pct := new(big.Rat).Quo(diff, baseRat)
	pct.Mul(pct, big.NewRat(100, 1))
	absDiff := new(big.Rat).Abs(diff)
	absPct := new(big.Rat).Abs(pct)
	return wins, trimRat(absDiff, 18), trimRat(absPct, 4)
}

func pathViaLabel(path MultiHopPath) string {
	parts := make([]string, 0, len(path.IntermediateTokens))
	for _, ref := range path.IntermediateTokens {
		label := ref.Symbol
		if chain, ok := chains.ByID(ref.ChainID); ok && chain.Name != "" {
			label = fmt.Sprintf("%s (%s)", ref.Symbol, chain.Name)
		}
		parts = append(parts, label)
	}
	if len(parts) == 0 {
		return "direct"
	}
	return strings.Join(parts, " → ")
}

func formatETA(seconds int) string {
	if seconds <= 0 {
		return "unknown ETA"
	}
	if seconds < 60 {
		return fmt.Sprintf("%ds", seconds)
	}
	minutes := seconds / 60
	rest := seconds % 60
	if minutes >= 60 {
		hours := minutes / 60
		rem := minutes % 60
		if rem > 0 {
			return fmt.Sprintf("%dh %dm", hours, rem)
		}
		return fmt.Sprintf("%dh", hours)
	}
	if rest > 0 {
		return fmt.Sprintf("%dm %ds", minutes, rest)
	}
	return fmt.Sprintf("%dm", minutes)
}

func appendUniqueWarnings(existing []string, values ...string) []string {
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
