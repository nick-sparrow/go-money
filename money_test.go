package money

import "testing"

func TestHumanToBaseUnits(t *testing.T) {
	tests := []struct {
		name  string
		human string
		asset string
		want  string
	}{
		{"usdc whole", "5.00", "usdc", "5000000"},
		{"usdc one", "1.00", "usdc", "1000000"},
		{"usdc zero", "0.00", "usdc", "0"},
		{"usdc int", "2", "usdc", "2000000"},
		{"usdc sub-micro", "0.000001", "usdc", "1"},
		{"xmr atomic", "2.000000000000", "xmr", "2000000000000"},
		{"xmr small", "0.0001", "xmr", "100000000"},
		{"xmr piconero", "0.000000000001", "xmr", "1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := HumanToBaseUnits(tt.human, tt.asset)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestHumanToBaseUnitsErrors(t *testing.T) {
	tests := []struct {
		name  string
		human string
		asset string
	}{
		{"empty", "", "usdc"},
		{"bad asset", "1.00", "btc"},
		{"garbage", "abc", "usdc"},
		{"too many decimals", "0.0000001", "usdc"},
		{"negative", "-1.00", "usdc"},
		{"xmr too many decimals", "0.0000000000001", "xmr"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := HumanToBaseUnits(tt.human, tt.asset); err == nil {
				t.Fatalf("expected error for %q/%q", tt.human, tt.asset)
			}
		})
	}
}

func TestComputeFee(t *testing.T) {
	tests := []struct {
		name string
		base string
		pct  int
		want string
	}{
		{"1 usdc 5%", "1000000", 5, "50000"},
		{"1 usdc 0%", "1000000", 0, "0"},
		{"zero amount", "0", 5, "0"},
		{"non-multiple rounding up", "1", 50, "1"},
		{"xmr 5%", "2000000000000", 5, "100000000000"},
		{"rounds up 100% of 1", "1", 100, "1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ComputeFee(tt.base, tt.pct)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestComputeFeeErrors(t *testing.T) {
	if _, err := ComputeFee("abc", 5); err == nil {
		t.Fatal("expected error for invalid base")
	}
	if _, err := ComputeFee("100", -1); err == nil {
		t.Fatal("expected error for negative pct")
	}
	if _, err := ComputeFee("100", 101); err == nil {
		t.Fatal("expected error for pct > 100")
	}
}
