package transaction

import (
	"encoding/base64"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/lfaoro/swap/internal/models"
)

var hexQuantityPattern = regexp.MustCompile(`^0x[0-9a-fA-F]+$`)

func isHexAddress(address string) bool {
	address = strings.TrimSpace(address)
	if len(address) != 42 || (!strings.HasPrefix(address, "0x") && !strings.HasPrefix(address, "0X")) {
		return false
	}
	for _, r := range address[2:] {
		if !isHexRune(r) {
			return false
		}
	}
	return true
}

func isZeroAddress(address string) bool {
	address = strings.TrimSpace(address)
	address = strings.TrimPrefix(strings.TrimPrefix(address, "0x"), "0X")
	return strings.Trim(address, "0") == ""
}

func isHexRune(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

func validateCalldata(data string) error {
	data = strings.TrimSpace(data)
	if data == "" {
		return fmt.Errorf("data is required for a contract call")
	}
	if !strings.HasPrefix(data, "0x") && !strings.HasPrefix(data, "0X") {
		return fmt.Errorf("data must be 0x-prefixed")
	}
	if len(data) < 10 {
		return fmt.Errorf("data is too short to contain a function selector")
	}
	if len(data)%2 != 0 {
		return fmt.Errorf("data must have an even number of hex characters")
	}
	for _, r := range data[2:] {
		if !isHexRune(r) {
			return fmt.Errorf("data contains non-hex characters")
		}
	}
	return nil
}

func validateQuantityField(name, value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if !hexQuantityPattern.MatchString(value) {
		return fmt.Errorf("%s must be a 0x-prefixed hex quantity", name)
	}
	return nil
}

// ValidateTransaction checks that an unsigned EVM transaction payload is
// structurally valid and belongs to the expected chain.
func ValidateTransaction(tx models.TransactionPayload, expectedChainID string) error {
	if !strings.EqualFold(strings.TrimSpace(tx.Type), "evm") {
		return fmt.Errorf("transaction type %q is not supported for wallet execution", tx.Type)
	}
	chainID := strings.TrimSpace(tx.ChainID)
	if chainID == "" {
		return fmt.Errorf("chain_id is required")
	}
	if expected := strings.TrimSpace(expectedChainID); expected != "" && chainID != expected {
		return fmt.Errorf("transaction chain_id %s does not match source chain %s", chainID, expected)
	}
	if !isHexAddress(tx.To) {
		return fmt.Errorf("to must be a valid 20-byte hex address")
	}
	if isZeroAddress(tx.To) {
		return fmt.Errorf("to must not be the zero address")
	}
	if tx.From != "" && !isHexAddress(tx.From) {
		return fmt.Errorf("from must be a valid 20-byte hex address")
	}
	if err := validateCalldata(tx.Data); err != nil {
		return err
	}
	for name, value := range map[string]string{
		"value":                    tx.Value,
		"gas_limit":                tx.GasLimit,
		"gas_price":                tx.GasPrice,
		"max_fee_per_gas":          tx.MaxFeePerGas,
		"max_priority_fee_per_gas": tx.MaxPriorityFeePerGas,
	} {
		if err := validateQuantityField(name, value); err != nil {
			return err
		}
	}
	return nil
}

// ValidateApproval checks an optional approval transaction payload.
func ValidateApproval(approval models.ApprovalPayload, expectedChainID string) error {
	if approval.Token != "" && !isHexAddress(approval.Token) {
		return fmt.Errorf("approval token must be a valid 20-byte hex address")
	}
	if approval.Spender != "" && !isHexAddress(approval.Spender) {
		return fmt.Errorf("approval spender must be a valid 20-byte hex address")
	}
	if err := ValidateTransaction(approval.Transaction, expectedChainID); err != nil {
		return fmt.Errorf("approval transaction: %w", err)
	}
	return nil
}

// ValidateBuildResponse validates the provider's swap and optional approval
// transaction before returning them for wallet signing.
func ValidateBuildResponse(resp models.SwapBuildResponse, expectedChainID string) error {
	if err := ValidateTransaction(resp.Transaction, expectedChainID); err != nil {
		return err
	}
	if resp.Approval != nil {
		if err := ValidateApproval(*resp.Approval, expectedChainID); err != nil {
			return err
		}
	}
	return nil
}

// ValidateSolanaTransaction checks a base64-encoded serialized Solana
// transaction returned by a provider.
func ValidateSolanaTransaction(tx models.TransactionPayload, expectedChainID string) error {
	if !strings.EqualFold(strings.TrimSpace(tx.Type), "solana") {
		return fmt.Errorf("transaction type %q is not supported for Solana execution", tx.Type)
	}
	chainID := strings.TrimSpace(tx.ChainID)
	if chainID == "" {
		return fmt.Errorf("chain_id is required")
	}
	if expected := strings.TrimSpace(expectedChainID); expected != "" && !strings.EqualFold(chainID, expected) {
		return fmt.Errorf("transaction chain_id %s does not match source chain %s", chainID, expected)
	}
	if !isSolanaAddress(tx.From) {
		return fmt.Errorf("from must be a valid Solana address")
	}
	if tx.To != "" && !isSolanaAddress(tx.To) {
		return fmt.Errorf("to must be a valid Solana address")
	}
	encoding := strings.ToLower(strings.TrimSpace(tx.Encoding))
	if encoding != "" && encoding != "base64" {
		return fmt.Errorf("unsupported Solana transaction encoding %q", tx.Encoding)
	}
	data := strings.TrimSpace(tx.Data)
	if data == "" {
		return fmt.Errorf("data is required for a Solana transaction")
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return fmt.Errorf("data must be valid base64: %w", err)
	}
	if len(raw) < 100 {
		return fmt.Errorf("decoded Solana transaction is too short")
	}
	if len(raw) > 2<<20 {
		return fmt.Errorf("decoded Solana transaction exceeds the size limit")
	}
	if v := strings.TrimSpace(tx.LastValidBlockHeight); v != "" {
		if _, err := strconv.ParseUint(v, 10, 64); err != nil {
			return fmt.Errorf("last_valid_block_height must be an unsigned integer")
		}
	}
	return nil
}

func isSolanaAddress(address string) bool {
	address = strings.TrimSpace(address)
	if len(address) < 32 || len(address) > 44 {
		return false
	}
	const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	for _, r := range address {
		if !strings.ContainsRune(alphabet, r) {
			return false
		}
	}
	return true
}
