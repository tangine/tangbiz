//ff:func feature=price type=util control=iteration dimension=1
//ff:what TestNonFinite — NaN·무한 수량·기본가는 대량 주문·쿠폰 조건을 채우지 않는다 (정상 값은 그대로)
package price

import (
	"math"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestNonFinite(t *testing.T) {
	ctx := tangine.NewContext()
	in := func(name string, v any) tangine.InSpec { return tangine.InSpec{Name: name, Value: v} }
	disc := &DiscountSpec{Name: "SAVE", Rate: 0.1}
	coupons := []Coupon{{Code: "SAVE", MinPrice: 100}}
	cases := []struct {
		name    string
		rule    func(tangine.Context, tangine.Backing) (float64, any)
		backing tangine.Backing
		want    float64
	}{
		{"IsBulkOrder +Inf", IsBulkOrder, tangine.Backing{in("quantity", math.Inf(1)), in("min-quantity", int64(10))}, -1},
		{"IsBulkOrder ok", IsBulkOrder, tangine.Backing{in("quantity", int64(10)), in("min-quantity", int64(10))}, 1},
		{"HasCoupon NaN base price", HasCoupon, tangine.Backing{in("discount", disc), in("base-price", math.NaN()), in("coupons", coupons)}, -1},
		{"HasCoupon +Inf base price", HasCoupon, tangine.Backing{in("discount", disc), in("base-price", math.Inf(1)), in("coupons", coupons)}, -1},
		{"HasCoupon ok", HasCoupon, tangine.Backing{in("discount", disc), in("base-price", 200.0), in("coupons", coupons)}, 1},
	}
	for _, c := range cases {
		if v, _ := c.rule(ctx, c.backing); v != c.want {
			t.Errorf("%s: got %v, want %v", c.name, v, c.want)
		}
	}
}
