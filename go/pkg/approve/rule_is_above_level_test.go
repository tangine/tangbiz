//ff:func feature=approve type=rule control=iteration dimension=1
//ff:what TestIsAboveLevelInputs — IsAboveLevel의 입력 오류·ApproverSpec 경로·level 입력 경로
package approve

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// TestIsAboveLevelInputs covers every branch of IsAboveLevel: a missing or
// non-numeric approver-level, the minimum from a typed *ApproverSpec (above,
// equal, below), the minimum from the level input (int64 literal, missing),
// and approver-level read as an int from a ctx path.
func TestIsAboveLevelInputs(t *testing.T) {
	lv := tangine.InSpec{Name: "approver-level", Value: int64(3)}
	cases := []struct {
		name    string
		backing tangine.Backing
		want    float64
		wantErr bool
	}{
		{"missing approver-level", tangine.Backing{&ApproverSpec{Level: 1}}, -1, true},
		{"non-numeric approver-level", tangine.Backing{tangine.InSpec{Name: "approver-level", Value: "high"}, &ApproverSpec{Level: 1}}, -1, true},
		{"spec above", tangine.Backing{lv, &ApproverSpec{Level: 2}}, 1, false},
		{"spec equal", tangine.Backing{lv, &ApproverSpec{Level: 3}}, 1, false},
		{"spec below", tangine.Backing{lv, &ApproverSpec{Level: 4}}, -1, false},
		{"level input above", tangine.Backing{lv, tangine.InSpec{Name: "level", Value: int64(2)}}, 1, false},
		{"level input below", tangine.Backing{lv, tangine.InSpec{Name: "level", Value: int64(5)}}, -1, false},
		{"level input missing", tangine.Backing{lv}, -1, true},
		{"approver-level int from ctx path", tangine.Backing{
			tangine.InSpec{Name: "approver-level", Path: []string{"approverLevel"}},
			tangine.InSpec{Name: "level", Value: int64(5)},
		}, 1, false},
	}
	ctx := tangine.NewContext()
	ctx.Set("approverLevel", 5)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ev := IsAboveLevel(ctx, c.backing)
			if _, isErr := ev.(error); got != c.want || isErr != c.wantErr {
				t.Errorf("got %v, %v; want %v (wantErr %v)", got, ev, c.want, c.wantErr)
			}
		})
	}
}
