//ff:func feature=price type=rule control=iteration dimension=1
//ff:what TestHasCouponInputs — HasCoupon의 쿠폰 적용·미적용과 discount·base-price·coupons 입력 오류
package price

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// TestHasCouponInputs covers every branch of HasCoupon: a coupon meeting its
// minimum (typed *DiscountSpec and discount input, evidence = discount), no
// coupon meeting it, and a missing discount, base-price or coupons.
func TestHasCouponInputs(t *testing.T) {
	db := &DiscountSpec{Name: "SAVE30", Rate: 0.3}
	base := tangine.InSpec{Name: "base-price", Path: []string{"basePrice"}}
	coupons := tangine.InSpec{Name: "coupons", Path: []string{"coupons"}}
	cases := []struct {
		name    string
		backing tangine.Backing
		want    float64
		wantEv  any
		wantErr bool
	}{
		{"typed spec meets min", tangine.Backing{base, coupons, db}, 1, db, false},
		{"discount input meets min", tangine.Backing{base, coupons, tangine.InSpec{Name: "discount", Value: db}}, 1, db, false},
		{"under min", tangine.Backing{tangine.InSpec{Name: "base-price", Value: int64(3000)}, coupons, db}, -1, nil, false},
		{"missing discount", tangine.Backing{base, coupons}, -1, nil, true},
		{"missing base-price", tangine.Backing{coupons, db}, -1, nil, true},
		{"missing coupons", tangine.Backing{base, db}, -1, nil, true},
	}
	ctx := tangine.NewContext()
	ctx.Set("basePrice", 10000.0)
	ctx.Set("coupons", []Coupon{{Code: "SAVE30", MinPrice: 5000}})
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ev := HasCoupon(ctx, c.backing)
			if _, isErr := ev.(error); got != c.want || isErr != c.wantErr || (!isErr && ev != c.wantEv) {
				t.Errorf("got %v, %v; want %v, %v (wantErr %v)", got, ev, c.want, c.wantEv, c.wantErr)
			}
		})
	}
}
