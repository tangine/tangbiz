//ff:func feature=price type=util control=sequence
//ff:what CapDiscount — 할인 한도와 원가를 적용해 최종 금액을 계산한다
package price

import (
	"fmt"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func CapDiscount(ctx toulmin.Context, backing toulmin.Backing) error {
	base, err := numArg(ctx, backing, "base-price")
	if err != nil {
		return err
	}
	total, err := numArg(ctx, backing, "total")
	if err != nil {
		return err
	}
	limit, err := numArg(ctx, backing, "cap")
	if err != nil {
		return err
	}
	if base < 0 || total < 0 {
		return fmt.Errorf("price: negative price or total")
	}
	if limit > 0 {
		total = min(limit, total)
	}
	total = min(total, base)
	if err := backing.Set(ctx, "discount", total); err != nil {
		return err
	}
	return backing.Set(ctx, "final", base-total)
}
