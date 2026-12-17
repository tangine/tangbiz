//ff:func feature=price type=util control=iteration dimension=1
//ff:what TestSumDiscountsInvalid — 잘못된 항목이나 합계 오버플로를 거부한다
package price

import (
	"math"
	"testing"

	tm "github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestSumDiscountsInvalid(t *testing.T) {
	spec := &DiscountSpec{Fixed: 1}
	huge := map[string]any{"discount": spec, "amount": math.MaxFloat64}
	for _, items := range []any{"bad", []any{false}, []any{huge, huge}, []any{map[string]any{"discount": spec, "amount": -1.}}, []any{map[string]any{"discount": spec, "amount": math.NaN()}}} {
		b := tm.Backing{tm.InSpec{Name: "items", Value: items}, tm.OutSpec{Name: "applied", Path: []string{"applied"}}, tm.OutSpec{Name: "total", Path: []string{"total"}}}
		if err := SumDiscounts(tm.NewContext(), b); err == nil {
			t.Fatal(items)
		}
	}
}
