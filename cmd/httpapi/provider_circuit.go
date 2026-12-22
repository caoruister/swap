package main

import (
	"fmt"
	"strings"
	"time"
)

func (p *ExternalQuoteProvider) circuitKey() string {
	if strings.TrimSpace(p.cKey) != "" {
		return p.cKey
	}
	return "external:" + strings.TrimSpace(p.baseURL) + "|" + normalizeExternalQuotePath(p.path)
}

func externalCircuitBeforeAttempt(key string, now time.Time) error {
	if strings.TrimSpace(key) == "" {
		return nil
	}

	externalCircuit.Lock()
	defer externalCircuit.Unlock()

	s, ok := externalCircuit.state[key]
	if !ok {
		return nil
	}
	if now.Before(s.openUntil) {
		remaining := s.openUntil.Sub(now).Round(time.Second)
		return fmt.Errorf("external provider circuit open for %s (%s remaining)", key, remaining)
	}

	if !s.openUntil.IsZero() {
		if s.halfOpenInFlight {
			return fmt.Errorf("external provider circuit open for %s (half-open probe in progress)", key)
		}
		// Cooldown has elapsed; allow exactly one probe call.
		s.halfOpenInFlight = true
		externalCircuit.state[key] = s
		return nil
	}

	if s.halfOpenInFlight {
		return fmt.Errorf("external provider circuit open for %s (half-open probe in progress)", key)
	}
	return nil
}

func externalCircuitRecordFailure(key string, threshold int, cooldown time.Duration, now time.Time) {
	if strings.TrimSpace(key) == "" || threshold <= 0 || cooldown <= 0 {
		return
	}

	externalCircuit.Lock()
	defer externalCircuit.Unlock()

	s := externalCircuit.state[key]
	if s.halfOpenInFlight {
		s.halfOpenInFlight = false
		if s.fails < threshold {
			s.fails = threshold
		}
		s.openUntil = now.Add(cooldown)
		externalCircuit.state[key] = s
		return
	}

	if !s.openUntil.IsZero() && now.After(s.openUntil) {
		s.fails = 0
		s.openUntil = time.Time{}
		s.halfOpenInFlight = false
	}

	s.fails++
	if s.fails >= threshold {
		s.openUntil = now.Add(cooldown)
		s.halfOpenInFlight = false
	}
	externalCircuit.state[key] = s
}

func externalCircuitRecordSuccess(key string) {
	if strings.TrimSpace(key) == "" {
		return
	}
	externalCircuit.Lock()
	defer externalCircuit.Unlock()
	delete(externalCircuit.state, key)
}
