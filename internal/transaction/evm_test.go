package transaction

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNormalizeQuantity(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"100000000000000000", "0x16345785d8a0000"},
		{"0", "0x0"},
		{"0x0000", "0x0"},
		{"0x10", "0x10"},
		{"250000", "0x3d090"},
		{"", ""},
		{"abc", "abc"},
	}
	for _, tc := range cases {
		if got := NormalizeQuantity(tc.in); got != tc.want {
			t.Errorf("NormalizeQuantity(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNormalizeDecimal(t *testing.T) {
	cases := map[string]string{
		"0x1":    "1",
		"42161":  "42161",
		"":       "",
		"0xA4B1": "42161",
	}
	for in, want := range cases {
		if got := NormalizeDecimal(in); got != want {
			t.Errorf("NormalizeDecimal(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestApproveCalldata(t *testing.T) {
	spender := "0x1231DEB6f5749EF6cE6943a275A1D3E7486F4EaE"
	data, err := ApproveCalldata(spender, "1000000")
	if err != nil {
		t.Fatalf("ApproveCalldata: %v", err)
	}
	if !strings.HasPrefix(data, "0x095ea7b3") {
		t.Fatalf("data = %q, want approve selector", data)
	}
	if len(data) != 2+8+64+64 {
		t.Fatalf("data length = %d, want 138", len(data))
	}
	if !strings.Contains(strings.ToLower(data), strings.ToLower(strings.TrimPrefix(spender, "0x"))) {
		t.Fatalf("data missing spender: %s", data)
	}
	if !strings.HasSuffix(data, strings.Repeat("0", 64-6)+"f4240") {
		t.Fatalf("data missing amount: %s", data)
	}

	if _, err := ApproveCalldata("0x123", "1"); err == nil {
		t.Error("expected invalid spender error")
	}
	if _, err := ApproveCalldata(spender, "0"); err == nil {
		t.Error("expected invalid amount error")
	}
	if _, err := ApproveCalldata(spender, "abc"); err == nil {
		t.Error("expected invalid amount error")
	}
}

func TestEVMPayload(t *testing.T) {
	p := EVM("0xa4b1", "0xfrom", "0xto", "0xdata", "100000000000000000", "250000", "", "1000000000", "500000000")
	if p.Type != "evm" || p.ChainID != "42161" {
		t.Fatalf("payload = %+v", p)
	}
	if p.Value != "0x16345785d8a0000" || p.GasLimit != "0x3d090" {
		t.Fatalf("quantities = %+v", p)
	}
	if p.GasPrice != "" || p.MaxFeePerGas != "0x3b9aca00" || p.MaxPriorityFeePerGas != "0x1dcd6500" {
		t.Fatalf("fee fields = %+v", p)
	}
}

func TestRawString(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{`"0xabc"`, "0xabc"},
		{`12345`, "12345"},
		{`null`, ""},
		{``, ""},
	}
	for _, tc := range cases {
		if got := RawString(json.RawMessage(tc.raw)); got != tc.want {
			t.Errorf("RawString(%s) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}
