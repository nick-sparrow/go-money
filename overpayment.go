package money

import "math/big"

// Overpayment describes an exact overpayment and whether it is large enough to
// warrant refund guidance. Small excesses remain recorded as overpaid but are
// not surfaced as alarming.
type Overpayment struct {
	Overpaid       bool
	RefundGuidance bool
}

// EvaluateOverpayment compares the paid amount with the expected amount and,
// for XMR payments, converts the excess to USD using the locked XMR/USD rate.
// The guidance threshold is max($0.05, 1% of the invoice). A missing or invalid
// rate fails safe by preserving refund guidance rather than hiding the excess.
func EvaluateOverpayment(expectedCrypto, paidCrypto, asset string, invoiceUSDCents int64, rateXMRUSD *string) Overpayment {
	expected, ok := baseUnits(expectedCrypto, asset)
	if !ok {
		return Overpayment{}
	}
	paid, ok := baseUnits(paidCrypto, asset)
	if !ok {
		return Overpayment{}
	}
	excess := new(big.Int).Sub(paid, expected)
	if excess.Sign() <= 0 {
		return Overpayment{}
	}
	result := Overpayment{Overpaid: true}
	if asset != "xmr" {
		return result
	}
	if rateXMRUSD == nil || *rateXMRUSD == "" {
		result.RefundGuidance = true
		return result
	}
	rate, ok := new(big.Rat).SetString(*rateXMRUSD)
	if !ok || rate.Sign() <= 0 {
		result.RefundGuidance = true
		return result
	}

	decimals, err := DecimalsFor(asset)
	if err != nil {
		return result
	}
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	excessUSD := new(big.Rat).SetFrac(excess, scale)
	excessUSD.Mul(excessUSD, rate)

	threshold := new(big.Rat).SetFrac(big.NewInt(5), big.NewInt(100))
	onePercent := new(big.Rat).SetFrac(
		big.NewInt(invoiceUSDCents),
		big.NewInt(10000),
	)
	if onePercent.Cmp(threshold) > 0 {
		threshold = onePercent
	}
	result.RefundGuidance = excessUSD.Cmp(threshold) >= 0
	return result
}

func baseUnits(human, asset string) (*big.Int, bool) {
	value, err := HumanToBaseUnits(human, asset)
	if err != nil {
		return nil, false
	}
	units, ok := new(big.Int).SetString(value, 10)
	if !ok {
		return nil, false
	}
	return units, true
}
