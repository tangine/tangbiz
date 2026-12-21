//ff:func feature=approve type=rule control=iteration dimension=1
//ff:what TestIsSmallAmountInputs — IsSmallAmount의 입력 오류·ThresholdSpec 경로·max 입력 경로
package approve

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// TestIsSmallAmountInputs covers every branch of IsSmallAmount: a missing or
// non-numeric amount, the threshold from a typed *ThresholdSpec (below,
// equal, above), the threshold from the max input (int64 literal, missing),
// and amount read as a float64 from a ctx path.
func TestIsSmallAmountInputs(t *testing.T) {
	amount := tangine.InSpec{Name: "amount", Value: int64(10000)}
	cases := []struct {
		name    string
		backing tangine.Backing
		want    float64
		wantErr bool
	}{
		{"missing amount", tangine.Backing{&ThresholdSpec{Max: 10000}}, -1, true},
		{"non-numeric amount", tangine.Backing{tangine.InSpec{Name: "amount", Value: "5000"}, &ThresholdSpec{Max: 10000}}, -1, true},
		{"spec small", tangine.Backing{amount, &ThresholdSpec{Max: 20000}}, 1, false},
		{"spec equal", tangine.Backing{amount, &ThresholdSpec{Max: 10000}}, 1, false},
		{"spec large", tangine.Backing{amount, &ThresholdSpec{Max: 5000}}, -1, false},
		{"max input small", tangine.Backing{amount, tangine.InSpec{Name: "max", Value: int64(10000)}}, 1, false},
		{"max input large", tangine.Backing{amount, tangine.InSpec{Name: "max", Value: int64(9999)}}, -1, false},
		{"max input missing", tangine.Backing{amount}, -1, true},
		{"amount float64 from ctx path", tangine.Backing{
			tangine.InSpec{Name: "amount", Path: []string{"amount"}},
			&ThresholdSpec{Max: 10000},
		}, 1, false},
	}
	ctx := tangine.NewContext()
	ctx.Set("amount", 5000.0)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ev := IsSmallAmount(ctx, c.backing)
			if _, isErr := ev.(error); got != c.want || isErr != c.wantErr {
				t.Errorf("got %v, %v; want %v (wantErr %v)", got, ev, c.want, c.wantErr)
			}
		})
	}
}
