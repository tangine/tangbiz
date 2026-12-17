# price

[Executable TANGO workflow](../../tango/bizdemo/Price.tango.md)

Evaluate each discount separately. Pass null for a denied discount. Sum the applied items and cap the total at the order price and any positive limit. Filter coupons by code before calling the example.

## Registered functions

`CalculateDiscount`, `SumDiscounts`, `CapDiscount`, `HasCoupon`, `IsMemberLevel`, `HasActivePromotion`, `IsAlreadyDiscounted`, `IsBulkOrder`

See [Funcs](funcs.go) for the input and output bindings. With the TANGO CLI and sibling modules in `go.work`, run `go test -v -count=1 -run TestExamples .` from `tangobiz/go` to check, generate and execute all six workflows.
