# tangobiz

Business rules and calculations for TANGO applications in Go. The host supplies the facts. The Markdown workflows decide which rules to evaluate and when to apply each calculation.

## Try the pricing workflow

[Price.tango.md](tango/bizdemo/Price.tango.md) combines coupons, membership discounts and promotions. For a 100,000 won order, a 20% coupon plus a 10% membership discount would total 30,000 won. With a 25,000 won cap, the customer pays 75,000 won. See the `cap` case in [TestPriceOrder](go/testdata/bizdemo_test.go).

Use a fresh context per order. Supply eligible coupons yourself. The coupon rule checks the minimum purchase amount. The orchestration lives in the example and the individual functions live in [price](go/price/).

| Example | Go package |
| --- | --- |
| [Approval](tango/bizdemo/Approve.tango.md) | [approve](go/approve/) |
| [Feature access](tango/bizdemo/Feature.tango.md) | [feature](go/feature/) |
| [Moderation](tango/bizdemo/Moderate.tango.md) | [moderate](go/moderate/) |
| [Policy](tango/bizdemo/Policy.tango.md) | [policy](go/policy/) |
| [State transitions](tango/bizdemo/State.tango.md) | [state](go/state/) |

## Run the Go tests

Use Go 1.27.5 and Git. Start in an empty directory. The [module](go/go.mod) resolves Toulmin through a local replacement, so keep the two repositories side by side.

```sh
git clone https://github.com/toulminhq/toulmin.git
git clone https://github.com/toulminhq/tangobiz.git
cd tangobiz/go
GOWORK=off go test ./...
```

When importing `github.com/toulminhq/tangobiz/go` from another module, include both Go modules in your workspace. Dependency modules' local replacements do not propagate to the importing module.

## Check the TANGO examples

Install the [TANGO CLI](https://github.com/toulminhq/tango) and ensure `tango` is on PATH. Continue from the previous directory. The following commands create a shared workspace in the checkout parent. For an existing workspace, use `go work use` instead of `go work init` and add only missing modules.

```sh
cd ../..
for lib in tangostd tangoweb tangocore; do
  git clone "https://github.com/toulminhq/$lib.git"
done
go work init ./toulmin/go ./tangobiz/go ./tangostd/go ./tangoweb/go ./tangocore/go
cd tangobiz/go
GOWORK=auto tango check md ../tango/bizdemo
go test -count=1 -v -run '^TestExamples$' .
```

The integration test generates Go from the examples and executes the workflow tests. It skips when the CLI or Go workspace is missing. Check for a PASS line for TestExamples.

## Contributors

[Park Jun Woo](https://github.com/park-jun-woo) leads design and development. [OpenAI Codex](https://github.com/codex) contributed to the implementation and documentation.

## License

[MIT](LICENSE). See [NOTICE](NOTICE) for dependency attribution.
