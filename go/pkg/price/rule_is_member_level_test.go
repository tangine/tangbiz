//ff:func feature=price type=rule control=iteration dimension=1
//ff:what TestIsMemberLevelInputs — IsMemberLevel의 입력 오류·MemberSpec 경로·level/discount 입력 경로
package price

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// TestIsMemberLevelInputs covers every branch of IsMemberLevel: a missing
// membership, the level and discount from a typed *MemberSpec (match,
// mismatch, empty membership), from the level and optional discount inputs
// (match with and without discount, missing level, mistyped discount).
func TestIsMemberLevelInputs(t *testing.T) {
	db := &DiscountSpec{Name: "gold", Rate: 0.1}
	gold := tangine.InSpec{Name: "membership", Path: []string{"membership"}}
	cases := []struct {
		name    string
		backing tangine.Backing
		want    float64
		wantEv  any
		wantErr bool
	}{
		{"missing membership", tangine.Backing{&MemberSpec{Level: "gold", Discount: db}}, -1, nil, true},
		{"spec match", tangine.Backing{gold, &MemberSpec{Level: "gold", Discount: db}}, 1, db, false},
		{"spec mismatch", tangine.Backing{gold, &MemberSpec{Level: "vip", Discount: db}}, -1, nil, false},
		{"empty membership", tangine.Backing{tangine.InSpec{Name: "membership", Value: ""}, tangine.InSpec{Name: "level", Value: ""}}, -1, nil, false},
		{"level input with discount", tangine.Backing{gold, tangine.InSpec{Name: "level", Value: "gold"}, tangine.InSpec{Name: "discount", Value: db}}, 1, db, false},
		{"level input without discount", tangine.Backing{gold, tangine.InSpec{Name: "level", Value: "gold"}}, 1, (*DiscountSpec)(nil), false},
		{"level input missing", tangine.Backing{gold}, -1, nil, true},
		{"discount wrong type", tangine.Backing{gold, tangine.InSpec{Name: "level", Value: "gold"}, tangine.InSpec{Name: "discount", Value: "gold"}}, -1, nil, true},
	}
	ctx := tangine.NewContext()
	ctx.Set("membership", "gold")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ev := IsMemberLevel(ctx, c.backing)
			if _, isErr := ev.(error); got != c.want || isErr != c.wantErr || (!isErr && ev != c.wantEv) {
				t.Errorf("got %v, %v; want %v, %v (wantErr %v)", got, ev, c.want, c.wantEv, c.wantErr)
			}
		})
	}
}
