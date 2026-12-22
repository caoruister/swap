// Package transaction normalizes provider transaction payloads for wallets.
package transaction

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"

	"github.com/lfaoro/swap/internal/models"
)

// NormalizeQuantity converts a decimal or hex string into a 0x-prefixed hex
// quantity suitable for Ethereum JSON-RPC transaction fields.
func NormalizeQuantity(value string) string {
	v := strings.TrimSpace(value)
	if v == "" {
		return ""
	}
	if strings.HasPrefix(v, "0x") || strings.HasPrefix(v, "0X") {
		hexPart := strings.TrimLeft(strings.ToLower(v[2:]), "0")
		if hexPart == "" {
			return "0x0"
		}
		return "0x" + hexPart
	}
	bi, ok := new(big.Int).SetString(v, 10)
	if !ok {
		return v
	}
	if bi.Sign() == 0 {
		return "0x0"
	}
	return "0x" + bi.Text(16)
}

// NormalizeDecimal converts a decimal or hex string into a decimal string.
func NormalizeDecimal(value string) string {
	v := strings.TrimSpace(value)
	if v == "" {
		return ""
	}
	if strings.HasPrefix(v, "0x") || strings.HasPrefix(v, "0X") {
		if bi, ok := new(big.Int).SetString(v[2:], 16); ok {
			return bi.String()
		}
		return v
	}
	return v
}

// EVM builds a normalized EVM transaction payload.
func EVM(chainID, from, to, data, value, gasLimit, gasPrice, maxFeePerGas, maxPriorityFeePerGas string) models.TransactionPayload {
	return models.TransactionPayload{
		Type:                 "evm",
		ChainID:              NormalizeDecimal(chainID),
		From:                 strings.TrimSpace(from),
		To:                   strings.TrimSpace(to),
		Data:                 strings.TrimSpace(data),
		Value:                NormalizeQuantity(value),
		GasLimit:             NormalizeQuantity(gasLimit),
		GasPrice:             NormalizeQuantity(gasPrice),
		MaxFeePerGas:         NormalizeQuantity(maxFeePerGas),
		MaxPriorityFeePerGas: NormalizeQuantity(maxPriorityFeePerGas),
	}
}

// ApproveCalldata encodes ERC20 approve(spender, amount) calldata.
func ApproveCalldata(spender, amountBaseUnits string) (string, error) {
	spender = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(spender)), "0x")
	if len(spender) != 40 {
		return "", fmt.Errorf("invalid spender address %q", spender)
	}
	if _, ok := new(big.Int).SetString(spender, 16); !ok {
		return "", fmt.Errorf("invalid spender address %q", spender)
	}
	amount, ok := new(big.Int).SetString(strings.TrimSpace(amountBaseUnits), 10)
	if !ok || amount.Sign() <= 0 {
		return "", fmt.Errorf("invalid approval amount %q", amountBaseUnits)
	}
	amountHex := amount.Text(16)
	if len(amountHex) > 64 {
		return "", fmt.Errorf("approval amount too large")
	}
	return "0x095ea7b3" + strings.Repeat("0", 24) + spender + strings.Repeat("0", 64-len(amountHex)) + amountHex, nil
}

// RawString extracts a string value from a JSON string or number.
func RawString(raw json.RawMessage) string {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return ""
	}
	if strings.HasPrefix(s, `"`) {
		var str string
		if err := json.Unmarshal(raw, &str); err == nil {
			return strings.TrimSpace(str)
		}
	}
	return s
}
