package quotehistory

import (
	"math/big"
	"sort"
	"time"
)

// TrendPoint aggregates quote outputs for one time bucket.
type TrendPoint struct {
	BucketStart          time.Time `json:"bucket_start"`
	Samples              int       `json:"samples"`
	HighestAmountOut     string    `json:"highest_amount_out,omitempty"`
	AverageAmountOut     string    `json:"average_amount_out,omitempty"`
	LowestAmountOut      string    `json:"lowest_amount_out,omitempty"`
	AverageBestAmountOut string    `json:"average_best_amount_out,omitempty"`
	AverageSpreadPercent string    `json:"average_spread_percent,omitempty"`
	BestProvider         string    `json:"best_provider,omitempty"`
}

// Trend is the response payload for historical quote output trends.
type Trend struct {
	BucketSeconds   int          `json:"bucket_seconds"`
	Samples         int          `json:"samples"`
	FirstRecordedAt time.Time    `json:"first_recorded_at,omitempty"`
	LastRecordedAt  time.Time    `json:"last_recorded_at,omitempty"`
	Points          []TrendPoint `json:"points"`
}

type trendAccumulator struct {
	start        time.Time
	samples      int
	highest      *big.Rat
	lowest       *big.Rat
	sumAll       *big.Rat
	allCount     int
	sumBest      *big.Rat
	spreadPctSum *big.Rat
	providerWins map[string]int
}

// AutoTrendBucket chooses a bucket duration for the given time span so a trend
// query stays compact while keeping useful resolution.
func AutoTrendBucket(span time.Duration) time.Duration {
	switch {
	case span <= 2*time.Hour:
		return time.Minute
	case span <= 6*time.Hour:
		return 5 * time.Minute
	case span <= 24*time.Hour:
		return 15 * time.Minute
	case span <= 72*time.Hour:
		return 30 * time.Minute
	case span <= 7*24*time.Hour:
		return time.Hour
	case span <= 30*24*time.Hour:
		return 6 * time.Hour
	default:
		return 24 * time.Hour
	}
}

// Trend aggregates matching snapshots into time buckets with highest, average
// and lowest executable quote outputs. A bucket with no executable quotes is
// omitted; a zero bucket selects AutoTrendBucket for the observed time span.
func (s *Store) Trend(filter Filter, bucket time.Duration) Trend {
	out := Trend{Points: []TrendPoint{}}
	if s == nil {
		if bucket <= 0 {
			bucket = AutoTrendBucket(0)
		}
		out.BucketSeconds = int(bucket.Seconds())
		return out
	}
	s.mu.Lock()
	snapshots := s.filterLocked(filter)
	s.mu.Unlock()
	if len(snapshots) == 0 {
		if bucket <= 0 {
			bucket = AutoTrendBucket(0)
		}
		out.BucketSeconds = int(bucket.Seconds())
		return out
	}

	var firstAt, lastAt time.Time
	for _, snapshot := range snapshots {
		if firstAt.IsZero() || snapshot.RecordedAt.Before(firstAt) {
			firstAt = snapshot.RecordedAt
		}
		if lastAt.IsZero() || snapshot.RecordedAt.After(lastAt) {
			lastAt = snapshot.RecordedAt
		}
	}
	if bucket <= 0 {
		bucket = AutoTrendBucket(lastAt.Sub(firstAt))
	}
	out.BucketSeconds = int(bucket.Seconds())
	out.FirstRecordedAt = firstAt
	out.LastRecordedAt = lastAt

	decimals := 0
	accumulators := map[int64]*trendAccumulator{}
	bucketKeys := make([]int64, 0, len(snapshots))

	for _, snapshot := range snapshots {
		if decimals <= 0 && snapshot.ToToken.Decimals > 0 {
			decimals = snapshot.ToToken.Decimals
		}
		var maxAmount, minAmount *big.Rat
		sumAmount := new(big.Rat)
		executable := 0
		for _, obs := range snapshot.Quotes {
			if !obs.Executable {
				continue
			}
			amount, err := parseRat(obs.AmountOut)
			if err != nil {
				continue
			}
			executable++
			sumAmount.Add(sumAmount, amount)
			if maxAmount == nil || amount.Cmp(maxAmount) > 0 {
				maxAmount = new(big.Rat).Set(amount)
			}
			if minAmount == nil || amount.Cmp(minAmount) < 0 {
				minAmount = new(big.Rat).Set(amount)
			}
		}
		if executable == 0 || maxAmount == nil || minAmount == nil {
			continue
		}

		start := snapshot.RecordedAt.UTC().Truncate(bucket)
		key := start.Unix()
		acc, ok := accumulators[key]
		if !ok {
			acc = &trendAccumulator{
				start:        start,
				highest:      new(big.Rat),
				lowest:       new(big.Rat),
				sumAll:       new(big.Rat),
				sumBest:      new(big.Rat),
				spreadPctSum: new(big.Rat),
				providerWins: map[string]int{},
			}
			accumulators[key] = acc
			bucketKeys = append(bucketKeys, key)
		}
		acc.samples++
		out.Samples++
		if acc.highest.Sign() == 0 || maxAmount.Cmp(acc.highest) > 0 {
			acc.highest.Set(maxAmount)
		}
		if acc.lowest.Sign() == 0 || minAmount.Cmp(acc.lowest) < 0 {
			acc.lowest.Set(minAmount)
		}
		acc.sumAll.Add(acc.sumAll, sumAmount)
		acc.allCount += executable
		acc.sumBest.Add(acc.sumBest, maxAmount)
		spread := new(big.Rat).Sub(maxAmount, minAmount)
		if maxAmount.Sign() > 0 {
			pct := new(big.Rat).Quo(spread, maxAmount)
			pct.Mul(pct, big.NewRat(100, 1))
			acc.spreadPctSum.Add(acc.spreadPctSum, pct)
		}
		if winner := bestProviderForSnapshot(snapshot, maxAmount); winner != "" {
			acc.providerWins[winner]++
		}
	}

	if decimals <= 0 {
		decimals = 18
	}
	sort.Slice(bucketKeys, func(i, j int) bool { return bucketKeys[i] < bucketKeys[j] })
	points := make([]TrendPoint, 0, len(bucketKeys))
	for _, key := range bucketKeys {
		acc := accumulators[key]
		samplesRat := big.NewRat(int64(acc.samples), 1)
		point := TrendPoint{
			BucketStart:          acc.start,
			Samples:              acc.samples,
			HighestAmountOut:     formatRat(acc.highest, decimals),
			LowestAmountOut:      formatRat(acc.lowest, decimals),
			AverageBestAmountOut: formatRat(new(big.Rat).Quo(acc.sumBest, samplesRat), decimals),
		}
		if acc.allCount > 0 {
			point.AverageAmountOut = formatRat(new(big.Rat).Quo(acc.sumAll, big.NewRat(int64(acc.allCount), 1)), decimals)
		}
		point.AverageSpreadPercent = formatRat(new(big.Rat).Quo(acc.spreadPctSum, samplesRat), 2)
		point.BestProvider = topProvider(acc.providerWins)
		points = append(points, point)
	}
	out.Points = points
	return out
}

func bestProviderForSnapshot(snapshot Snapshot, maxAmount *big.Rat) string {
	if snapshot.BestProvider != "" {
		return providerKey(snapshot.BestProvider)
	}
	for _, obs := range snapshot.Quotes {
		if !obs.Executable {
			continue
		}
		amount, err := parseRat(obs.AmountOut)
		if err != nil {
			continue
		}
		if amount.Cmp(maxAmount) == 0 {
			return providerKey(obs.Provider)
		}
	}
	return ""
}

func topProvider(wins map[string]int) string {
	bestName := ""
	bestWins := 0
	for name, count := range wins {
		if count > bestWins || (count == bestWins && (bestName == "" || name < bestName)) {
			bestName = name
			bestWins = count
		}
	}
	return bestName
}
