# go-money

Exact decimal arithmetic for money and crypto amounts in Go. **No `float64`.**

This package was extracted from a production backend that handled payments and
payouts. Amounts such as `0.000000000001` cannot be represented losslessly as a
`float64`, so all conversions use `math/big` and return an error instead of
silently rounding.

## Install

```bash
go get github.com/nick-sparrow/go-money
```

## API

| Function | Purpose |
| --- | --- |
| `HumanToBaseUnits(human, asset string) (string, error)` | `"5.00"` USDC → `"5000000"` atomic units |
| `BaseToHumanString(base, asset string) (string, error)` | `"5000000"` → `"5.000000"` for display |
| `ComputeFee(amountBase string, pct int) (string, error)` | Integer fee with round-up, so the platform never under-collects |
| `EvaluateOverpayment(expected, paid, asset string, invoiceUSDCents int64, rate *string) Overpayment` | Detect an overpayment and decide whether refund guidance is warranted |

Supported assets today: **USDC** (6 decimals), **XMR** (12), **MATIC** (18).
`DecimalsFor` is a small switch; adding an asset is a one-line change.

## Example

```go
base, err := money.HumanToBaseUnits("0.000000000001", "xmr")
if err != nil {
    return err
}
// base == "1"

fee, err := money.ComputeFee("1000000", 5)
if err != nil {
    return err
}
// fee == "50000" (5% of 1 USDC, in base units)

display, err := money.BaseToHumanString("5000000", "usdc")
// display == "5.000000"
```

## Why integer money

- `HumanToBaseUnits` rejects more precision than the asset supports.
- `ComputeFee` rounds up to the next base unit.
- `EvaluateOverpayment` compares base units and, for XMR, converts the excess
  with a locked rate. A missing or invalid rate fails safe by keeping refund
  guidance enabled instead of hiding the excess.

## Tests

```bash
go test ./...
go vet ./...
```

## License

MIT. See [LICENSE](./LICENSE).
