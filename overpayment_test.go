package money

import "testing"

func rate(value string) *string { return &value }

func TestEvaluateOverpayment(t *testing.T) {
	tests := []struct {
		name         string
		expected     string
		paid         string
		asset        string
		invoiceCents int64
		rate         *string
		wantOverpaid bool
		wantGuidance bool
	}{
		{
			name:     "exact payment is not overpaid",
			expected: "1", paid: "1", asset: "xmr", invoiceCents: 10000, rate: rate("100"),
			wantOverpaid: false, wantGuidance: false,
		},
		{
			name:     "one atomic unit over is below the threshold",
			expected: "1", paid: "1.000000000001", asset: "xmr", invoiceCents: 10000, rate: rate("100"),
			wantOverpaid: true, wantGuidance: false,
		},
		{
			name:     "one percent threshold is meaningful",
			expected: "1", paid: "1.01", asset: "xmr", invoiceCents: 10000, rate: rate("100"),
			wantOverpaid: true, wantGuidance: true,
		},
		{
			name:     "above threshold shows guidance",
			expected: "1", paid: "1.02", asset: "xmr", invoiceCents: 10000, rate: rate("100"),
			wantOverpaid: true, wantGuidance: true,
		},
		{
			name:     "five cent floor applies to small invoices",
			expected: "1", paid: "1.0005", asset: "xmr", invoiceCents: 100, rate: rate("100"),
			wantOverpaid: true, wantGuidance: true,
		},
		{
			name:     "locked rate conversion uses the payment rate",
			expected: "1", paid: "1.01", asset: "xmr", invoiceCents: 10000, rate: rate("300.50"),
			wantOverpaid: true, wantGuidance: true,
		},
		{
			name:     "missing rate preserves guidance",
			expected: "1", paid: "2", asset: "xmr", invoiceCents: 10000, rate: nil,
			wantOverpaid: true, wantGuidance: true,
		},
		{
			name:     "invalid rate preserves guidance",
			expected: "1", paid: "2", asset: "xmr", invoiceCents: 10000, rate: rate("not-a-rate"),
			wantOverpaid: true, wantGuidance: true,
		},
		{
			name:     "below threshold production-shaped excess is quiet",
			expected: "0.004", paid: "0.004004", asset: "xmr", invoiceCents: 500, rate: rate("1250"),
			wantOverpaid: true, wantGuidance: false,
		},
		{
			name:     "production-shaped meaningful excess shows guidance",
			expected: "0.004", paid: "0.00408", asset: "xmr", invoiceCents: 500, rate: rate("1250"),
			wantOverpaid: true, wantGuidance: true,
		},
		{
			name:     "invalid paid amount is not overpaid",
			expected: "1", paid: "bad", asset: "xmr", invoiceCents: 10000, rate: rate("100"),
			wantOverpaid: false, wantGuidance: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EvaluateOverpayment(tt.expected, tt.paid, tt.asset, tt.invoiceCents, tt.rate)
			if got.Overpaid != tt.wantOverpaid || got.RefundGuidance != tt.wantGuidance {
				t.Fatalf("got overpaid=%v guidance=%v, want overpaid=%v guidance=%v", got.Overpaid, got.RefundGuidance, tt.wantOverpaid, tt.wantGuidance)
			}
		})
	}
}
