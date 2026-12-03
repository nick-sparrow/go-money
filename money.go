// Package money provides decimal-safe conversions between human-readable
// crypto amounts (e.g. "5.00") and integer base/atomic units (e.g. 5000000
// micro-USDC) used for on-chain operations and payout math.
//
// A human amount of "0.000000000001" XMR can only be represented losslessly
// via big.Rat; float64 would corrupt such values. All conversions here are
// exact rational arithmetic.
package money

import (
	"fmt"
	"math/big"
	"strings"
)

const (
	// USDCDecimals is the number of base units per whole USDC (ERC-20).
	USDCDecimals = 6
	// XMRDecimals is the number of atomic units (piconero) per whole XMR.
	XMRDecimals = 12
	// MATICDecimals is the number of wei per whole MATIC (Polygon native).
	MATICDecimals = 18
)

// DecimalsFor returns the number of base units per whole coin for an asset.
func DecimalsFor(asset string) (int, error) {
	switch strings.ToLower(asset) {
	case "usdc":
		return USDCDecimals, nil
	case "xmr":
		return XMRDecimals, nil
	case "matic":
		return MATICDecimals, nil
	default:
		return 0, fmt.Errorf("money: unsupported asset %q", asset)
	}
}

// HumanToBaseUnits converts a human-readable decimal amount (e.g. "5.00") to
// an integer string in base units (e.g. "5000000") using exact rational math.
// Leading/trailing zeros and more decimals than the asset supports are
// rejected.
func HumanToBaseUnits(human, asset string) (string, error) {
	if human == "" {
		return "", fmt.Errorf("money: empty amount")
	}
	decimals, err := DecimalsFor(asset)
	if err != nil {
		return "", err
	}
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)

	// Parse "int.fraction" with big.Rat to guarantee exactness.
	rat, ok := new(big.Rat).SetString(human)
	if !ok || rat == nil {
		return "", fmt.Errorf("money: invalid decimal amount %q", human)
	}
	if rat.Sign() < 0 {
		return "", fmt.Errorf("money: amount must be non-negative %q", human)
	}

	// base = human * 10^decimals, as an integer.
	base := new(big.Int).Mul(rat.Num(), scale)
	base.Quo(base, rat.Denom())

	// Reject inputs that are not whole after scaling (too many decimals).
	check := new(big.Int).Mul(base, rat.Denom())
	if check.Cmp(new(big.Int).Mul(rat.Num(), scale)) != 0 {
		return "", fmt.Errorf("money: %q has more precision than %s supports (%d decimals)", human, strings.ToUpper(asset), decimals)
	}
	return base.String(), nil
}

// ComputeFee returns `pct` percent of amountBase using pure integer math,
// rounding up to the nearest base unit so the platform never under-collects
// its fee. amountBase and the result are in base units.
func ComputeFee(amountBase string, pct int) (string, error) {
	if pct < 0 || pct > 100 {
		return "", fmt.Errorf("money: fee percent out of range %d", pct)
	}
	amount, ok := new(big.Int).SetString(amountBase, 10)
	if !ok || amount == nil {
		return "", fmt.Errorf("money: invalid base amount %q", amountBase)
	}
	if amount.Sign() < 0 {
		return "", fmt.Errorf("money: amount must be non-negative %q", amountBase)
	}
	num := new(big.Int).Mul(amount, big.NewInt(int64(pct)))
	dquo := new(big.Int).Quo(num, big.NewInt(100))
	rquo := new(big.Int).Rem(num, big.NewInt(100))
	if rquo.Sign() != 0 {
		dquo.Add(dquo, big.NewInt(1))
	}
	return dquo.String(), nil
}

// BaseToHumanString converts a base-unit amount string back to a human
// decimal string (e.g. "5000000" -> "5.000000"), for display/debugging.
func BaseToHumanString(base string, asset string) (string, error) {
	decimals, err := DecimalsFor(asset)
	if err != nil {
		return "", err
	}
	amt, ok := new(big.Int).SetString(base, 10)
	if !ok || amt == nil {
		return "", fmt.Errorf("money: invalid base amount %q", base)
	}
	s := amt.String()
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	}
	for len(s) <= decimals {
		s = "0" + s
	}
	intPart := s[:len(s)-decimals]
	fracPart := s[len(s)-decimals:]
	if neg {
		intPart = "-" + intPart
	}
	return intPart + "." + fracPart, nil
}
