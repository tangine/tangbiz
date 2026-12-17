//ff:func feature=price type=util control=sequence
//ff:what CalculateDiscount — 할인 한 건의 금액과 기준을 반환한다
package price

import (
	"fmt"
	"math"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func CalculateDiscount(ctx toulmin.Context, backing toulmin.Backing) error {
	base, err := numArg(ctx, backing, "base-price")
	if err != nil {
		return err
	}
	if base < 0 {
		return fmt.Errorf("price: negative base price")
	}
	// An explicit null clears this slot when a previous evaluation qualified.
	if v, present := backing.Get(ctx, "discount"); present && v == nil {
		return backing.Set(ctx, "item", nil)
	}
	spec, err := discountArg(ctx, backing)
	if err != nil {
		return err
	}
	if err = spec.Validate(); err != nil {
		return err
	}
	amount := calcDiscount(base, spec)
	if math.IsInf(amount, 0) || math.IsNaN(amount) {
		return fmt.Errorf("price: non-finite discount")
	}
	return backing.Set(ctx, "item", map[string]any{"amount": amount, "discount": spec})
}
