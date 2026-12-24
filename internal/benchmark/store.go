// Package benchmark stores anonymized wallet-vs-SwapMesh quote comparisons and
// aggregates them for the public benchmark page. Samples contain only chain,
// token, amount, wallet label and observed output amounts; no addresses,
// emails or user identifiers are stored.
package benchmark

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultMaxSamples bounds retained benchmark samples.
	DefaultMaxSamples = 5000
	// DefaultRecentLimit is the number of recent samples returned in a summary.
	DefaultRecentLimit = 20
	// MaxRecentLimit caps the recent samples returned in a summary.
	MaxRecentLimit = 100
)

// Sample is one anonymized wallet quote compared against SwapMesh quotes for
// the same pair and amount.
type Sample struct {
	ID                      string    `json:"id"`
	RecordedAt              time.Time `json:"recorded_at"`
	Wallet                  string    `json:"wallet"`
	FromChainID             string    `json:"from_chain_id"`
	ToChainID               string    `json:"to_chain_id"`
	FromChainName           string    `json:"from_chain_name,omitempty"`
	ToChainName             string    `json:"to_chain_name,omitempty"`
	FromToken               string    `json:"from_token"`
	ToToken                 string    `json:"to_token"`
	Amount                  string    `json:"amount"`
	WalletAmountOut         string    `json:"wallet_amount_out"`
	SwapMeshWalletAmountOut string    `json:"swapmesh_wallet_amount_out,omitempty"`
	SwapMeshWalletProvider  string    `json:"swapmesh_wallet_provider,omitempty"`
	SwapMeshDirectAmountOut string    `json:"swapmesh_direct_amount_out,omitempty"`
	SwapMeshDirectProvider  string    `json:"swapmesh_direct_provider,omitempty"`
	Method                  string    `json:"method,omitempty"`
}

// SampleResult includes derived comparison fields for one sample.
type SampleResult struct {
	Sample
	SwapMeshBestAmountOut  string `json:"swapmesh_best_amount_out,omitempty"`
	SwapMeshBestProvider   string `json:"swapmesh_best_provider,omitempty"`
	WalletRouteDiffPercent string `json:"wallet_route_diff_percent,omitempty"`
	DirectRouteDiffPercent string `json:"direct_route_diff_percent,omitempty"`
	BestDiffPercent        string `json:"best_diff_percent,omitempty"`
	SwapMeshBetter         bool   `json:"swapmesh_better"`
}

// Totals summarizes all benchmark samples.
type Totals struct {
	Samples                int        `json:"samples"`
	Wallets                int        `json:"wallets"`
	Pairs                  int        `json:"pairs"`
	SwapMeshBetter         int        `json:"swapmesh_better"`
	SwapMeshBetterPercent  string     `json:"swapmesh_better_percent,omitempty"`
	AverageBestDiffPercent string     `json:"average_best_diff_percent,omitempty"`
	FirstRecordedAt        *time.Time `json:"first_recorded_at,omitempty"`
	LastRecordedAt         *time.Time `json:"last_recorded_at,omitempty"`
}

// WalletSummary aggregates samples for one wallet label.
type WalletSummary struct {
	Wallet                    string     `json:"wallet"`
	Samples                   int        `json:"samples"`
	SwapMeshBetter            int        `json:"swapmesh_better"`
	SwapMeshBetterPercent     string     `json:"swapmesh_better_percent,omitempty"`
	WalletRouteSamples        int        `json:"wallet_route_samples"`
	DirectRouteSamples        int        `json:"direct_route_samples"`
	AvgWalletRouteDiffPercent string     `json:"average_wallet_route_diff_percent,omitempty"`
	AvgDirectRouteDiffPercent string     `json:"average_direct_route_diff_percent,omitempty"`
	AvgBestDiffPercent        string     `json:"average_best_diff_percent,omitempty"`
	LastRecordedAt            *time.Time `json:"last_recorded_at,omitempty"`
}

// PairSummary aggregates samples for one route and amount.
type PairSummary struct {
	FromChainID              string     `json:"from_chain_id"`
	ToChainID                string     `json:"to_chain_id"`
	FromChainName            string     `json:"from_chain_name,omitempty"`
	ToChainName              string     `json:"to_chain_name,omitempty"`
	FromToken                string     `json:"from_token"`
	ToToken                  string     `json:"to_token"`
	Amount                   string     `json:"amount"`
	Samples                  int        `json:"samples"`
	SwapMeshBetter           int        `json:"swapmesh_better"`
	SwapMeshBetterPercent    string     `json:"swapmesh_better_percent,omitempty"`
	AverageWalletAmountOut   string     `json:"average_wallet_amount_out,omitempty"`
	AverageSwapMeshWalletOut string     `json:"average_swapmesh_wallet_amount_out,omitempty"`
	AverageSwapMeshDirectOut string     `json:"average_swapmesh_direct_amount_out,omitempty"`
	AverageBestDiffPercent   string     `json:"average_best_diff_percent,omitempty"`
	LastRecordedAt           *time.Time `json:"last_recorded_at,omitempty"`
}

// Summary is the public benchmark aggregation response.
type Summary struct {
	GeneratedAt time.Time       `json:"generated_at"`
	Totals      Totals          `json:"totals"`
	Wallets     []WalletSummary `json:"wallets"`
	Pairs       []PairSummary   `json:"pairs"`
	Recent      []SampleResult  `json:"recent"`
}

// Options configures a benchmark store.
type Options struct {
	// Path enables JSONL persistence when non-empty.
	Path string
	// Max bounds retained samples. Zero uses DefaultMaxSamples.
	Max int
}

// Store keeps benchmark samples in memory with optional JSONL persistence.
type Store struct {
	mu      sync.Mutex
	path    string
	max     int
	now     func() time.Time
	seq     uint64
	samples []Sample
}

// NewStore creates a benchmark store, loading persisted samples when path is set.
func NewStore(opts Options) (*Store, error) {
	s := &Store{
		path: strings.TrimSpace(opts.Path),
		max:  opts.Max,
		now:  func() time.Time { return time.Now().UTC() },
	}
	if s.max <= 0 {
		s.max = DefaultMaxSamples
	}
	if s.path == "" {
		return s, nil
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

// Path returns the configured persistence path.
func (s *Store) Path() string {
	if s == nil {
		return ""
	}
	return s.path
}

func (s *Store) load() error {
	file, err := os.Open(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read benchmark store %s: %w", s.path, err)
	}
	defer file.Close()
	loaded := make([]Sample, 0, 128)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var sample Sample
		if err := json.Unmarshal([]byte(line), &sample); err != nil {
			continue
		}
		if sample.Wallet == "" || sample.RecordedAt.IsZero() {
			continue
		}
		sample = normalizeSample(sample)
		loaded = append(loaded, sample)
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read benchmark store %s: %w", s.path, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(loaded) > s.max {
		loaded = loaded[len(loaded)-s.max:]
	}
	s.samples = loaded
	return nil
}

// Record stores one benchmark sample, assigning an id and timestamp when missing.
func (s *Store) Record(sample Sample) (Sample, error) {
	if s == nil {
		return Sample{}, fmt.Errorf("benchmark store is not configured")
	}
	sample = normalizeSample(sample)
	if sample.ID == "" {
		id, err := newSampleID()
		if err != nil {
			return Sample{}, err
		}
		sample.ID = id
	}
	if sample.RecordedAt.IsZero() {
		sample.RecordedAt = s.now().UTC()
	}
	sample.RecordedAt = sample.RecordedAt.UTC()

	s.mu.Lock()
	defer s.mu.Unlock()
	s.samples = append(s.samples, sample)
	pruned := false
	if len(s.samples) > s.max {
		s.samples = s.samples[len(s.samples)-s.max:]
		pruned = true
	}
	if s.path == "" {
		return sample, nil
	}
	if pruned {
		if err := s.rewriteLocked(); err != nil {
			return Sample{}, err
		}
		return sample, nil
	}
	if err := s.appendLocked(sample); err != nil {
		return Sample{}, err
	}
	return sample, nil
}

// Samples returns copies of all stored samples ordered oldest first.
func (s *Store) Samples() []Sample {
	if s == nil {
		return []Sample{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Sample, len(s.samples))
	copy(out, s.samples)
	return out
}

// Summary aggregates stored samples and returns the most recent entries.
func (s *Store) Summary(recentLimit int) Summary {
	if s == nil {
		return emptySummary(time.Now().UTC(), recentLimit)
	}
	s.mu.Lock()
	samples := make([]Sample, len(s.samples))
	copy(samples, s.samples)
	now := s.now().UTC()
	s.mu.Unlock()
	if recentLimit <= 0 {
		recentLimit = DefaultRecentLimit
	}
	if recentLimit > MaxRecentLimit {
		recentLimit = MaxRecentLimit
	}
	summary := Summarize(samples, recentLimit)
	summary.GeneratedAt = now
	return summary
}

func emptySummary(now time.Time, recentLimit int) Summary {
	if recentLimit <= 0 {
		recentLimit = DefaultRecentLimit
	}
	if recentLimit > MaxRecentLimit {
		recentLimit = MaxRecentLimit
	}
	return Summary{
		GeneratedAt: now,
		Wallets:     []WalletSummary{},
		Pairs:       []PairSummary{},
		Recent:      []SampleResult{},
	}
}

func normalizeSample(sample Sample) Sample {
	sample.ID = strings.TrimSpace(sample.ID)
	sample.Wallet = strings.ToLower(strings.TrimSpace(sample.Wallet))
	sample.FromChainID = strings.TrimSpace(sample.FromChainID)
	sample.ToChainID = strings.TrimSpace(sample.ToChainID)
	sample.FromChainName = strings.TrimSpace(sample.FromChainName)
	sample.ToChainName = strings.TrimSpace(sample.ToChainName)
	sample.FromToken = strings.ToUpper(strings.TrimSpace(sample.FromToken))
	sample.ToToken = strings.ToUpper(strings.TrimSpace(sample.ToToken))
	sample.Amount = strings.TrimSpace(sample.Amount)
	sample.WalletAmountOut = strings.TrimSpace(sample.WalletAmountOut)
	sample.SwapMeshWalletAmountOut = strings.TrimSpace(sample.SwapMeshWalletAmountOut)
	sample.SwapMeshWalletProvider = strings.ToLower(strings.TrimSpace(sample.SwapMeshWalletProvider))
	sample.SwapMeshDirectAmountOut = strings.TrimSpace(sample.SwapMeshDirectAmountOut)
	sample.SwapMeshDirectProvider = strings.ToLower(strings.TrimSpace(sample.SwapMeshDirectProvider))
	sample.Method = strings.ToLower(strings.TrimSpace(sample.Method))
	if sample.Method == "" {
		sample.Method = "manual"
	}
	return sample
}

func newSampleID() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate benchmark sample id: %w", err)
	}
	return "bm-" + hex.EncodeToString(buf), nil
}

func (s *Store) appendLocked(sample Sample) error {
	line, err := json.Marshal(sample)
	if err != nil {
		return fmt.Errorf("encode benchmark sample: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create benchmark store dir: %w", err)
	}
	file, err := os.OpenFile(s.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open benchmark store %s: %w", s.path, err)
	}
	if _, err := file.Write(append(line, '\n')); err != nil {
		_ = file.Close()
		return fmt.Errorf("write benchmark store %s: %w", s.path, err)
	}
	return file.Close()
}

func (s *Store) rewriteLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create benchmark store dir: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".benchmark-*")
	if err != nil {
		return fmt.Errorf("create benchmark temp file: %w", err)
	}
	writer := bufio.NewWriter(tmp)
	for _, sample := range s.samples {
		line, err := json.Marshal(sample)
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
			return fmt.Errorf("encode benchmark sample: %w", err)
		}
		if _, err := writer.Write(append(line, '\n')); err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
			return fmt.Errorf("write benchmark temp file: %w", err)
		}
	}
	if err := writer.Flush(); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("flush benchmark temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("close benchmark temp file: %w", err)
	}
	if err := os.Rename(tmp.Name(), s.path); err != nil {
		_ = os.Remove(tmp.Name())
		return fmt.Errorf("replace benchmark store: %w", err)
	}
	return nil
}

type comparison struct {
	bestAmount   string
	bestProvider string
	walletDiff   *float64
	directDiff   *float64
	bestDiff     *float64
	better       bool
	smWallet     *float64
	smDirect     *float64
}

func compareSample(sample Sample) comparison {
	var c comparison
	walletRat, ok := parseRat(sample.WalletAmountOut)
	if !ok || walletRat.Sign() <= 0 {
		return c
	}
	type candidate struct {
		amount   string
		provider string
		rat      *big.Rat
	}
	var candidates []candidate
	if rat, ok := parseRat(sample.SwapMeshWalletAmountOut); ok && rat.Sign() > 0 {
		candidates = append(candidates, candidate{sample.SwapMeshWalletAmountOut, sample.SwapMeshWalletProvider, rat})
		diff := diffPercent(walletRat, rat)
		c.smWallet = &diff
		c.walletDiff = &diff
	}
	if rat, ok := parseRat(sample.SwapMeshDirectAmountOut); ok && rat.Sign() > 0 {
		candidates = append(candidates, candidate{sample.SwapMeshDirectAmountOut, sample.SwapMeshDirectProvider, rat})
		diff := diffPercent(walletRat, rat)
		c.smDirect = &diff
		c.directDiff = &diff
	}
	if len(candidates) == 0 {
		return c
	}
	best := candidates[0]
	for _, candidate := range candidates[1:] {
		if candidate.rat.Cmp(best.rat) > 0 {
			best = candidate
		}
	}
	bestDiff := diffPercent(walletRat, best.rat)
	c.bestAmount = best.amount
	c.bestProvider = best.provider
	c.bestDiff = &bestDiff
	c.better = best.rat.Cmp(walletRat) > 0
	return c
}

func parseRat(value string) (*big.Rat, bool) {
	v := strings.TrimSpace(value)
	if v == "" {
		return nil, false
	}
	rat, ok := new(big.Rat).SetString(v)
	if !ok {
		return nil, false
	}
	return rat, true
}

func diffPercent(base, candidate *big.Rat) float64 {
	if base == nil || candidate == nil || base.Sign() <= 0 {
		return 0
	}
	diff := new(big.Rat).Sub(candidate, base)
	diff.Quo(diff, base)
	diff.Mul(diff, big.NewRat(100, 1))
	value, _ := diff.Float64()
	return value
}

func formatPercent(value float64) string {
	return strconv.FormatFloat(value, 'f', 2, 64)
}

func formatAverage(sum *big.Rat, count int) string {
	if count <= 0 || sum == nil {
		return ""
	}
	avg := new(big.Rat).Quo(sum, big.NewRat(int64(count), 1))
	text := avg.FloatString(8)
	text = strings.TrimRight(text, "0")
	text = strings.TrimRight(text, ".")
	if text == "" || text == "-" {
		return "0"
	}
	return text
}

// Evaluate derives comparison fields for one sample without storing it.
func Evaluate(sample Sample) SampleResult {
	return sampleResult(normalizeSample(sample))
}

func sampleResult(sample Sample) SampleResult {
	c := compareSample(sample)
	result := SampleResult{
		Sample:                sample,
		SwapMeshBestAmountOut: c.bestAmount,
		SwapMeshBestProvider:  c.bestProvider,
		SwapMeshBetter:        c.better,
	}
	if c.walletDiff != nil {
		result.WalletRouteDiffPercent = formatPercent(*c.walletDiff)
	}
	if c.directDiff != nil {
		result.DirectRouteDiffPercent = formatPercent(*c.directDiff)
	}
	if c.bestDiff != nil {
		result.BestDiffPercent = formatPercent(*c.bestDiff)
	}
	return result
}

// Summarize computes wallet and pair aggregates from samples.
func Summarize(samples []Sample, recentLimit int) Summary {
	if recentLimit <= 0 {
		recentLimit = DefaultRecentLimit
	}
	if recentLimit > MaxRecentLimit {
		recentLimit = MaxRecentLimit
	}
	summary := Summary{
		Wallets: []WalletSummary{},
		Pairs:   []PairSummary{},
		Recent:  []SampleResult{},
	}
	if len(samples) == 0 {
		return summary
	}
	type walletAcc struct {
		samples       int
		better        int
		walletSamples int
		directSamples int
		walletDiffSum float64
		directDiffSum float64
		bestDiffSum   float64
		bestDiffCount int
		lastRecorded  time.Time
	}
	type pairAcc struct {
		base          Sample
		samples       int
		better        int
		walletSum     *big.Rat
		walletCount   int
		smWalletSum   *big.Rat
		smWalletCount int
		smDirectSum   *big.Rat
		smDirectCount int
		bestDiffSum   float64
		bestDiffCount int
		lastRecorded  time.Time
	}
	walletAccs := map[string]*walletAcc{}
	pairAccs := map[string]*pairAcc{}
	pairOrder := make([]string, 0)
	var firstRecorded, lastRecorded time.Time
	totalBetter := 0
	totalBestDiffSum := 0.0
	totalBestDiffCount := 0

	for _, raw := range samples {
		sample := normalizeSample(raw)
		if sample.Wallet == "" {
			continue
		}
		if sample.RecordedAt.IsZero() {
			continue
		}
		c := compareSample(sample)
		recorded := sample.RecordedAt.UTC()
		if firstRecorded.IsZero() || recorded.Before(firstRecorded) {
			firstRecorded = recorded
		}
		if lastRecorded.IsZero() || recorded.After(lastRecorded) {
			lastRecorded = recorded
		}
		wa := walletAccs[sample.Wallet]
		if wa == nil {
			wa = &walletAcc{}
			walletAccs[sample.Wallet] = wa
		}
		wa.samples++
		if recorded.After(wa.lastRecorded) {
			wa.lastRecorded = recorded
		}
		if c.better {
			wa.better++
			totalBetter++
		}
		if c.walletDiff != nil {
			wa.walletSamples++
			wa.walletDiffSum += *c.walletDiff
		}
		if c.directDiff != nil {
			wa.directSamples++
			wa.directDiffSum += *c.directDiff
		}
		if c.bestDiff != nil {
			wa.bestDiffSum += *c.bestDiff
			wa.bestDiffCount++
			totalBestDiffSum += *c.bestDiff
			totalBestDiffCount++
		}

		pairKey := strings.Join([]string{
			strings.ToLower(sample.FromChainID),
			strings.ToLower(sample.ToChainID),
			sample.FromToken,
			sample.ToToken,
			sample.Amount,
		}, "|")
		pa := pairAccs[pairKey]
		if pa == nil {
			pa = &pairAcc{
				base:        sample,
				walletSum:   new(big.Rat),
				smWalletSum: new(big.Rat),
				smDirectSum: new(big.Rat),
			}
			pairAccs[pairKey] = pa
			pairOrder = append(pairOrder, pairKey)
		}
		pa.samples++
		if recorded.After(pa.lastRecorded) {
			pa.lastRecorded = recorded
		}
		if c.better {
			pa.better++
		}
		if rat, ok := parseRat(sample.WalletAmountOut); ok && rat.Sign() > 0 {
			pa.walletSum.Add(pa.walletSum, rat)
			pa.walletCount++
		}
		if rat, ok := parseRat(sample.SwapMeshWalletAmountOut); ok && rat.Sign() > 0 {
			pa.smWalletSum.Add(pa.smWalletSum, rat)
			pa.smWalletCount++
		}
		if rat, ok := parseRat(sample.SwapMeshDirectAmountOut); ok && rat.Sign() > 0 {
			pa.smDirectSum.Add(pa.smDirectSum, rat)
			pa.smDirectCount++
		}
		if c.bestDiff != nil {
			pa.bestDiffSum += *c.bestDiff
			pa.bestDiffCount++
		}
	}

	totalSamples := 0
	for _, wa := range walletAccs {
		totalSamples += wa.samples
	}
	totals := Totals{
		Samples:         totalSamples,
		Wallets:         len(walletAccs),
		Pairs:           len(pairAccs),
		SwapMeshBetter:  totalBetter,
		FirstRecordedAt: timePtr(firstRecorded),
		LastRecordedAt:  timePtr(lastRecorded),
	}
	if totalSamples > 0 {
		totals.SwapMeshBetterPercent = formatPercent(float64(totalBetter) / float64(totalSamples) * 100)
	}
	if totalBestDiffCount > 0 {
		totals.AverageBestDiffPercent = formatPercent(totalBestDiffSum / float64(totalBestDiffCount))
	}
	summary.Totals = totals

	walletNames := make([]string, 0, len(walletAccs))
	for name := range walletAccs {
		walletNames = append(walletNames, name)
	}
	sort.Strings(walletNames)
	for _, name := range walletNames {
		wa := walletAccs[name]
		item := WalletSummary{
			Wallet:             name,
			Samples:            wa.samples,
			SwapMeshBetter:     wa.better,
			WalletRouteSamples: wa.walletSamples,
			DirectRouteSamples: wa.directSamples,
			LastRecordedAt:     timePtr(wa.lastRecorded),
		}
		if wa.samples > 0 {
			item.SwapMeshBetterPercent = formatPercent(float64(wa.better) / float64(wa.samples) * 100)
		}
		if wa.walletSamples > 0 {
			item.AvgWalletRouteDiffPercent = formatPercent(wa.walletDiffSum / float64(wa.walletSamples))
		}
		if wa.directSamples > 0 {
			item.AvgDirectRouteDiffPercent = formatPercent(wa.directDiffSum / float64(wa.directSamples))
		}
		if wa.bestDiffCount > 0 {
			item.AvgBestDiffPercent = formatPercent(wa.bestDiffSum / float64(wa.bestDiffCount))
		}
		summary.Wallets = append(summary.Wallets, item)
	}

	type rankedPair struct {
		key   string
		acc   *pairAcc
		stats PairSummary
	}
	ranked := make([]rankedPair, 0, len(pairOrder))
	for _, key := range pairOrder {
		pa := pairAccs[key]
		item := PairSummary{
			FromChainID:              pa.base.FromChainID,
			ToChainID:                pa.base.ToChainID,
			FromChainName:            pa.base.FromChainName,
			ToChainName:              pa.base.ToChainName,
			FromToken:                pa.base.FromToken,
			ToToken:                  pa.base.ToToken,
			Amount:                   pa.base.Amount,
			Samples:                  pa.samples,
			SwapMeshBetter:           pa.better,
			AverageWalletAmountOut:   formatAverage(pa.walletSum, pa.walletCount),
			AverageSwapMeshWalletOut: formatAverage(pa.smWalletSum, pa.smWalletCount),
			AverageSwapMeshDirectOut: formatAverage(pa.smDirectSum, pa.smDirectCount),
			LastRecordedAt:           timePtr(pa.lastRecorded),
		}
		if pa.samples > 0 {
			item.SwapMeshBetterPercent = formatPercent(float64(pa.better) / float64(pa.samples) * 100)
		}
		if pa.bestDiffCount > 0 {
			item.AverageBestDiffPercent = formatPercent(pa.bestDiffSum / float64(pa.bestDiffCount))
		}
		ranked = append(ranked, rankedPair{key: key, acc: pa, stats: item})
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].stats.Samples != ranked[j].stats.Samples {
			return ranked[i].stats.Samples > ranked[j].stats.Samples
		}
		return ranked[i].key < ranked[j].key
	})
	for _, item := range ranked {
		summary.Pairs = append(summary.Pairs, item.stats)
	}

	count := 0
	for i := len(samples) - 1; i >= 0 && count < recentLimit; i-- {
		sample := normalizeSample(samples[i])
		if sample.Wallet == "" || sample.RecordedAt.IsZero() {
			continue
		}
		summary.Recent = append(summary.Recent, sampleResult(sample))
		count++
	}
	return summary
}

func timePtr(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}
	out := value.UTC()
	return &out
}

// NormalizeWalletLabel validates and normalizes a wallet label for samples.
func NormalizeWalletLabel(raw string) (string, error) {
	label := strings.ToLower(strings.TrimSpace(raw))
	if label == "" {
		return "", fmt.Errorf("wallet label is required (for example okx, metamask, trust, phantom)")
	}
	if len(label) > 32 {
		return "", fmt.Errorf("wallet label must be at most 32 characters")
	}
	for _, r := range label {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			continue
		}
		return "", fmt.Errorf("wallet label may contain only letters, digits, '.', '-' and '_'")
	}
	return label, nil
}
