package pricing

import "testing"

func TestNormalizeDecimalString(t *testing.T) {
	valid := []struct {
		in   string
		want string
	}{
		{"1", "1"},
		{" 0.500 ", "0.5"},
		{"001.000", "1"},
		{".5", "0.5"},
		{"0", "0"},
		{"000", "0"},
		{"123.45600", "123.456"},
	}
	for _, tc := range valid {
		got, err := NormalizeDecimalString(tc.in)
		if err != nil {
			t.Fatalf("NormalizeDecimalString(%q) unexpected error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("NormalizeDecimalString(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	for _, in := range []string{"", "abc", "-1", "1.2.3", "1e3", "1,000"} {
		if _, err := NormalizeDecimalString(in); err == nil {
			t.Errorf("NormalizeDecimalString(%q) expected error, got nil", in)
		}
	}
}

func TestValidatePositive(t *testing.T) {
	if got, err := ValidatePositive("0.000001"); err != nil || got != "0.000001" {
		t.Fatalf("ValidatePositive = (%q, %v), want (0.000001, nil)", got, err)
	}
	for _, in := range []string{"0", "0.000", "-1", "abc"} {
		if _, err := ValidatePositive(in); err == nil {
			t.Errorf("ValidatePositive(%q) expected error, got nil", in)
		}
	}
}

func TestDecimalToBaseUnits(t *testing.T) {
	cases := []struct {
		amount   string
		decimals int
		want     string
	}{
		{"1", 18, "1000000000000000000"},
		{"0.1", 18, "100000000000000000"},
		{"0.5", 6, "500000"},
		{"100", 6, "100000000"},
		{"0.001", 8, "100000"},
		{"0.123456789", 6, "123456"},
		{"1", 0, "1"},
	}
	for _, tc := range cases {
		got, err := DecimalToBaseUnits(tc.amount, tc.decimals)
		if err != nil {
			t.Fatalf("DecimalToBaseUnits(%q, %d): unexpected error: %v", tc.amount, tc.decimals, err)
		}
		if got != tc.want {
			t.Errorf("DecimalToBaseUnits(%q, %d) = %q, want %q", tc.amount, tc.decimals, got, tc.want)
		}
	}
	if _, err := DecimalToBaseUnits("not-a-number", 18); err == nil {
		t.Error("expected error for invalid amount")
	}
	if _, err := DecimalToBaseUnits("1", -1); err == nil {
		t.Error("expected error for negative decimals")
	}
}

func TestBaseUnitsToDecimal(t *testing.T) {
	cases := []struct {
		raw      string
		decimals int
		want     string
	}{
		{"1000000", 6, "1"},
		{"1234567", 6, "1.234567"},
		{"1", 6, "0.000001"},
		{"0", 18, "0"},
		{"100000000000000000", 18, "0.1"},
		{"200000000", 6, "200"},
		{"123", 0, "123"},
	}
	for _, tc := range cases {
		got, err := BaseUnitsToDecimal(tc.raw, tc.decimals)
		if err != nil {
			t.Fatalf("BaseUnitsToDecimal(%q, %d): unexpected error: %v", tc.raw, tc.decimals, err)
		}
		if got != tc.want {
			t.Errorf("BaseUnitsToDecimal(%q, %d) = %q, want %q", tc.raw, tc.decimals, got, tc.want)
		}
	}
	for _, raw := range []string{"", "1.5", "abc", "-"} {
		if _, err := BaseUnitsToDecimal(raw, 6); err == nil {
			t.Errorf("BaseUnitsToDecimal(%q) expected error, got nil", raw)
		}
	}
}

func TestIsBaseUnits(t *testing.T) {
	if !IsBaseUnits("123456") {
		t.Error("expected digits to be base units")
	}
	for _, in := range []string{"", "1.5", "12a", "-1"} {
		if IsBaseUnits(in) {
			t.Errorf("IsBaseUnits(%q) = true, want false", in)
		}
	}
}

func TestCompare(t *testing.T) {
	cmp, err := Compare("1.5", "1.50")
	if err != nil || cmp != 0 {
		t.Fatalf("Compare(1.5,1.50) = (%d,%v), want (0,nil)", cmp, err)
	}
	cmp, err = Compare("2", "1.999999")
	if err != nil || cmp != 1 {
		t.Fatalf("Compare(2,1.999999) = (%d,%v), want (1,nil)", cmp, err)
	}
	cmp, err = Compare("0.000001", "0.000002")
	if err != nil || cmp != -1 {
		t.Fatalf("Compare = (%d,%v), want (-1,nil)", cmp, err)
	}
	if _, err := Compare("abc", "1"); err == nil {
		t.Error("expected error for invalid decimal")
	}
}
