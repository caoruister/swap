package transaction

import (
	"strings"
	"testing"

	"github.com/lfaoro/swap/internal/models"
)

func validEVMTransaction() models.TransactionPayload {
	return models.TransactionPayload{
		Type:     "evm",
		ChainID:  "42161",
		From:     "0x552008c0f6870c2f77e5cC1d2eb9bdff03e30Ea0",
		To:       "0x1231DEB6f5749EF6cE6943a275A1D3E7486F4EaE",
		Data:     "0xdeadbeef",
		Value:    "0x16345785d8a0000",
		GasLimit: "0x3d090",
	}
}

func TestValidateTransaction(t *testing.T) {
	tx := validEVMTransaction()
	if err := ValidateTransaction(tx, "42161"); err != nil {
		t.Fatalf("valid transaction rejected: %v", err)
	}

	cases := []struct {
		name string
		edit func(*models.TransactionPayload)
		want string
	}{
		{"wrong type", func(tx *models.TransactionPayload) { tx.Type = "solana" }, "not supported"},
		{"missing chain", func(tx *models.TransactionPayload) { tx.ChainID = "" }, "chain_id is required"},
		{"chain mismatch", func(tx *models.TransactionPayload) { tx.ChainID = "1" }, "does not match source chain"},
		{"invalid to", func(tx *models.TransactionPayload) { tx.To = "0x123" }, "to must be a valid"},
		{"zero to", func(tx *models.TransactionPayload) { tx.To = "0x0000000000000000000000000000000000000000" }, "zero address"},
		{"invalid from", func(tx *models.TransactionPayload) { tx.From = "bad" }, "from must be a valid"},
		{"missing data", func(tx *models.TransactionPayload) { tx.Data = "" }, "data is required"},
		{"short data", func(tx *models.TransactionPayload) { tx.Data = "0xdead" }, "too short"},
		{"odd data", func(tx *models.TransactionPayload) { tx.Data = "0xdeadbeef1" }, "even number"},
		{"non-hex data", func(tx *models.TransactionPayload) { tx.Data = "0xzzzzzzzz" }, "non-hex"},
		{"bad value", func(tx *models.TransactionPayload) { tx.Value = "1000" }, "value must be"},
		{"bad gas", func(tx *models.TransactionPayload) { tx.GasLimit = "0xzz" }, "gas_limit must be"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tx := validEVMTransaction()
			tc.edit(&tx)
			err := ValidateTransaction(tx, "42161")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want substring %q", err, tc.want)
			}
		})
	}

	// Empty expected chain allows any non-empty chain.
	if err := ValidateTransaction(validEVMTransaction(), ""); err != nil {
		t.Fatalf("empty expected chain rejected: %v", err)
	}
}

func TestValidateApprovalAndBuildResponse(t *testing.T) {
	tx := validEVMTransaction()
	approvalTx := models.TransactionPayload{
		Type:    "evm",
		ChainID: "42161",
		From:    tx.From,
		To:      "0xaf88d065e77c8cC2239327C5EDb3A432268e5831",
		Data:    "0x095ea7b30000000000000000000000001231deb6f5749ef6ce6943a275a1d3e7486f4eae",
		Value:   "0x0",
	}
	approval := models.ApprovalPayload{
		Token:       "0xaf88d065e77c8cC2239327C5EDb3A432268e5831",
		Spender:     "0x1231DEB6f5749EF6cE6943a275A1D3E7486F4EaE",
		Transaction: approvalTx,
	}
	if err := ValidateApproval(approval, "42161"); err != nil {
		t.Fatalf("valid approval rejected: %v", err)
	}
	bad := approval
	bad.Token = "0xbad"
	if err := ValidateApproval(bad, "42161"); err == nil || !strings.Contains(err.Error(), "approval token") {
		t.Fatalf("bad approval token error = %v", err)
	}
	bad = approval
	bad.Spender = "0xbad"
	if err := ValidateApproval(bad, "42161"); err == nil || !strings.Contains(err.Error(), "approval spender") {
		t.Fatalf("bad approval spender error = %v", err)
	}

	resp := models.SwapBuildResponse{Transaction: tx, Approval: &approval}
	if err := ValidateBuildResponse(resp, "42161"); err != nil {
		t.Fatalf("valid build response rejected: %v", err)
	}
	resp.Approval = &bad
	if err := ValidateBuildResponse(resp, "42161"); err == nil || !strings.Contains(err.Error(), "approval") {
		t.Fatalf("bad build approval error = %v", err)
	}
}

func TestValidateSolanaTransaction(t *testing.T) {
	data := make([]byte, 160)
	tx := models.TransactionPayload{
		Type:                 "solana",
		ChainID:              "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp",
		From:                 "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM",
		Data:                 "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
		Encoding:             "base64",
		LastValidBlockHeight: "462681997",
	}
	_ = data
	if err := ValidateSolanaTransaction(tx, "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp"); err != nil {
		t.Fatalf("valid Solana transaction rejected: %v", err)
	}
	cases := []struct {
		name string
		edit func(*models.TransactionPayload)
		want string
	}{
		{"wrong type", func(tx *models.TransactionPayload) { tx.Type = "evm" }, "not supported for Solana"},
		{"missing chain", func(tx *models.TransactionPayload) { tx.ChainID = "" }, "chain_id is required"},
		{"chain mismatch", func(tx *models.TransactionPayload) { tx.ChainID = "eip155:1" }, "does not match source chain"},
		{"bad from", func(tx *models.TransactionPayload) { tx.From = "0x123" }, "valid Solana address"},
		{"bad encoding", func(tx *models.TransactionPayload) { tx.Encoding = "hex" }, "encoding"},
		{"missing data", func(tx *models.TransactionPayload) { tx.Data = "" }, "data is required"},
		{"bad base64", func(tx *models.TransactionPayload) { tx.Data = "not-base64!" }, "valid base64"},
		{"short tx", func(tx *models.TransactionPayload) { tx.Data = "AAAA" }, "too short"},
		{"bad block height", func(tx *models.TransactionPayload) { tx.LastValidBlockHeight = "abc" }, "last_valid_block_height"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			copy := tx
			tc.edit(&copy)
			err := ValidateSolanaTransaction(copy, "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestValidateSolanaInstructions(t *testing.T) {
	const chainID = "solana:5eykt4UsFv8P8NJdTREpY1vzqKqZKvdp"
	tx := models.TransactionPayload{
		Type:    "solana",
		ChainID: chainID,
		From:    "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM",
		SolanaInstructions: []models.SolanaInstruction{
			{
				ProgramID: "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA",
				Keys: []models.SolanaInstructionKey{
					{Pubkey: "9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM", IsSigner: true, IsWritable: true},
				},
				Data: "AQIDBA==",
			},
		},
		SolanaLookupTables: []string{"11111111111111111111111111111111"},
		SolanaSigners:      []string{strings.TrimSpace(strings.Repeat("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA==", 1))},
	}
	// 64 zero bytes in base64.
	tx.SolanaSigners[0] = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=="
	if err := ValidateSolanaTransaction(tx, chainID); err != nil {
		t.Fatalf("valid Solana instructions rejected: %v", err)
	}
	if err := ValidateSolanaInstructions(tx.SolanaInstructions, tx.SolanaLookupTables, nil); err != nil {
		t.Fatalf("ValidateSolanaInstructions rejected valid payload: %v", err)
	}

	cases := []struct {
		name string
		edit func(*models.TransactionPayload)
		want string
	}{
		{"both data and instructions", func(tx *models.TransactionPayload) { tx.Data = "AAAA" }, "cannot both"},
		{"bad encoding", func(tx *models.TransactionPayload) { tx.Encoding = "base64" }, "encoding"},
		{"bad program id", func(tx *models.TransactionPayload) { tx.SolanaInstructions[0].ProgramID = "0x123" }, "program_id"},
		{"bad key", func(tx *models.TransactionPayload) { tx.SolanaInstructions[0].Keys[0].Pubkey = "not-a-key" }, "pubkey"},
		{"bad instruction data", func(tx *models.TransactionPayload) { tx.SolanaInstructions[0].Data = "not-base64!" }, "valid base64"},
		{"bad lookup table", func(tx *models.TransactionPayload) { tx.SolanaLookupTables[0] = "bad" }, "lookup_tables"},
		{"bad signer", func(tx *models.TransactionPayload) { tx.SolanaSigners[0] = "AAAA" }, "64 bytes"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			copy := tx
			copy.SolanaInstructions = append([]models.SolanaInstruction(nil), tx.SolanaInstructions...)
			copy.SolanaInstructions[0].Keys = append([]models.SolanaInstructionKey(nil), tx.SolanaInstructions[0].Keys...)
			copy.SolanaLookupTables = append([]string(nil), tx.SolanaLookupTables...)
			copy.SolanaSigners = append([]string(nil), tx.SolanaSigners...)
			tc.edit(&copy)
			err := ValidateSolanaTransaction(copy, chainID)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want substring %q", err, tc.want)
			}
		})
	}
}
