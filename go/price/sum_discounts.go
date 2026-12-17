//ff:func feature=price type=util control=iteration dimension=1
//ff:what SumDiscounts — 미적용 항목은 건너뛰고 입력 순서로 할인액을 더한다
package price

import (
	"fmt"
	"math"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func SumDiscounts(ctx toulmin.Context, backing toulmin.Backing) error {
	items, err := toulmin.Arg[[]any](ctx, backing, "items")
	if err != nil {
		return err
	}
	applied := make([]*DiscountSpec, 0, len(items))
	var total float64
	for i, item := range items {
		if item == nil {
			continue
		}
		line, _ := item.(map[string]any)
		spec, _ := line["discount"].(*DiscountSpec)
		amount, ok := line["amount"].(float64)
		if !ok || spec == nil || amount < 0 || math.IsNaN(amount) || math.IsInf(total+amount, 0) {
			return fmt.Errorf("price: invalid discount item %d", i)
		}
		total += amount
		applied = append(applied, spec)
	}
	if err := backing.Set(ctx, "applied", applied); err != nil {
		return err
	}
	return backing.Set(ctx, "total", total)
}
