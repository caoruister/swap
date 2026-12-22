// Package pricing contains exact decimal and base-unit amount helpers.
package pricing

import (
	"fmt"
	"math/big"
	"strings"
)

// NormalizeDecimalString validates a human-readable decimal amount and strips
// redundant leading/trailing zeros. It rejects negative values and exponents.
func NormalizeDecimalString(value string) (string, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return "", fmt.Errorf("empty amount")
	}
	if strings.HasPrefix(v, "+") {
		v = v[1:]
	}
	if strings.HasPrefix(v, "-") {
		return "", fmt.Errorf("amount must be non-negative")
	}
	if strings.Count(v, ".") > 1 {
		return "", fmt.Errorf("invalid decimal amount %q", value)
	}
	intPart, fracPart := v, ""
	if idx := strings.IndexByte(v, '.'); idx >= 0 {
		intPart, fracPart = v[:idx], v[idx+1:]
	}
	if intPart == "" && fracPart == "" {
		return "", fmt.Errorf("invalid decimal amount %q", value)
	}
	if intPart == "" {
		intPart = "0"
	}
	if !allDigits(intPart) || !allDigits(fracPart) {
		return "", fmt.Errorf("invalid decimal amount %q", value)
	}
	intPart = strings.TrimLeft(intPart, "0")
	if intPart == "" {
		intPart = "0"
	}
	fracPart = strings.TrimRight(fracPart, "0")
	if fracPart == "" {
		return intPart, nil
	}
	return intPart + "." + fracPart, nil
}

// ValidatePositive validates a human-readable amount and rejects zero.
func ValidatePositive(value string) (string, error) {
	norm, err := NormalizeDecimalString(value)
	if err != nil {
		return "", err
	}
	if norm == "0" {
		return "", fmt.Errorf("amount must be positive")
	}
	return norm, nil
}

// DecimalToBaseUnits converts a human-readable decimal amount into integer base
// units. Extra fractional digits beyond decimals are truncated.
func DecimalToBaseUnits(amount string, decimals int) (string, error) {
	if decimals < 0 {
		return "", fmt.Errorf("invalid decimals %d", decimals)
	}
	norm, err := NormalizeDecimalString(amount)
	if err != nil {
		return "", err
	}
	intPart, fracPart := norm, ""
	if idx := strings.IndexByte(norm, '.'); idx >= 0 {
		intPart, fracPart = norm[:idx], norm[idx+1:]
	}
	if len(fracPart) > decimals {
		fracPart = fracPart[:decimals]
	}
	if pad := decimals - len(fracPart); pad > 0 {
		fracPart += strings.Repeat("0", pad)
	}
	combined := intPart + fracPart
	bi, ok := new(big.Int).SetString(combined, 10)
	if !ok {
		return "", fmt.Errorf("invalid decimal amount %q", amount)
	}
	return bi.String(), nil
}

// BaseUnitsToDecimal converts an integer base-unit string into a normalized
// decimal amount. Non-integer inputs return an error.
func BaseUnitsToDecimal(raw string, decimals int) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("empty amount")
	}
	if decimals < 0 {
		return "", fmt.Errorf("invalid decimals %d", decimals)
	}
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	if s == "" || !allDigits(s) {
		return "", fmt.Errorf("invalid base units amount %q", raw)
	}
	s = strings.TrimLeft(s, "0")
	if s == "" {
		return "0", nil
	}
	if decimals == 0 {
		if neg {
			return "-" + s, nil
		}
		return s, nil
	}
	if len(s) <= decimals {
		s = strings.Repeat("0", decimals-len(s)) + s
	}
	intPart := strings.TrimLeft(s[:len(s)-decimals], "0")
	if intPart == "" {
		intPart = "0"
	}
	fracPart := strings.TrimRight(s[len(s)-decimals:], "0")
	out := intPart
	if fracPart != "" {
		out += "." + fracPart
	}
	if neg {
		out = "-" + out
	}
	return out, nil
}

// IsBaseUnits reports whether raw is a non-empty string of decimal digits.
func IsBaseUnits(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return false
	}
	return allDigits(s)
}

// Compare compares two decimal amounts numerically.
func Compare(a, b string) (int, error) {
	ra, err := parseDecimalRat(a)
	if err != nil {
		return 0, err
	}
	rb, err := parseDecimalRat(b)
	if err != nil {
		return 0, err
	}
	return ra.Cmp(rb), nil
}

func parseDecimalRat(value string) (*big.Rat, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return nil, fmt.Errorf("empty amount")
	}
	r, ok := new(big.Rat).SetString(v)
	if !ok {
		return nil, fmt.Errorf("invalid decimal amount %q", value)
	}
	return r, nil
}

func allDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
