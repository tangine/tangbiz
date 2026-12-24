//ff:func feature=price type=rule control=iteration dimension=1
//ff:what TestHasActivePromotionInputs — HasActivePromotion의 활성·비활성과 discount·promotions 입력 오류
package price

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// TestHasActivePromotionInputs covers every branch of HasActivePromotion: an
// active promotion named like the discount (typed *DiscountSpec and discount
// input, evidence = discount), an inactive or differently named one, and a
// missing discount or promotions.
func TestHasActivePromotionInputs(t *testing.T) {
	db := &DiscountSpec{Name: "blackfriday", Fixed: 5000}
	promos := tangine.InSpec{Name: "promotions", Path: []string{"promotions"}}
	cases := []struct {
		name    string
		backing tangine.Backing
		want    float64
		wantEv  any
		wantErr bool
	}{
		{"typed spec active", tangine.Backing{promos, db}, 1, db, false},
		{"discount input active", tangine.Backing{promos, tangine.InSpec{Name: "discount", Value: db}}, 1, db, false},
		{"not active", tangine.Backing{promos, &DiscountSpec{Name: "summer"}}, -1, nil, false},
		{"missing discount", tangine.Backing{promos}, -1, nil, true},
		{"missing promotions", tangine.Backing{db}, -1, nil, true},
	}
	ctx := tangine.NewContext()
	ctx.Set("promotions", []Promotion{{Name: "summer", Active: false}, {Name: "blackfriday", Active: true}})
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ev := HasActivePromotion(ctx, c.backing)
			if _, isErr := ev.(error); got != c.want || isErr != c.wantErr || (!isErr && ev != c.wantEv) {
				t.Errorf("got %v, %v; want %v, %v (wantErr %v)", got, ev, c.want, c.wantEv, c.wantErr)
			}
		})
	}
}
