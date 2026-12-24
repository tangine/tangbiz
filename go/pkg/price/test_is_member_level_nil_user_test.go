//ff:func feature=price type=rule control=sequence
//ff:what TestIsMemberLevel_NilUser — tests IsMemberLevel with nil user
package price

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsMemberLevel_NilUser(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set("membership", "")
	mb := &MemberSpec{Level: "basic", Discount: &DiscountSpec{}}
	in := tangine.InSpec{Name: "membership", Path: []string{"membership"}}
	got, _ := IsMemberLevel(ctx, tangine.Backing{in, mb})
	if got != -1 {
		t.Error("expected -1 for nil user")
	}
}
