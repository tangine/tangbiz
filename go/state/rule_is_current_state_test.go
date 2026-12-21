//ff:func feature=state type=rule control=iteration dimension=1
//ff:what TestIsCurrentStateRule — IsCurrentState: 일치 +1, 불일치 -1, 입력 오류
package state

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsCurrentStateRule(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set("from", "pending")
	ctx.Set("currentState", "pending")
	from := tangine.InSpec{Name: "from", Path: []string{"from"}}
	current := tangine.InSpec{Name: "current-state", Path: []string{"currentState"}}
	tests := []struct {
		name    string
		backing tangine.Backing
		want    float64
		wantErr bool
	}{
		{"match", tangine.Backing{from, current}, 1, false},
		{"mismatch", tangine.Backing{tangine.InSpec{Name: "from", Value: "draft"}, current}, -1, false},
		{"from missing", tangine.Backing{current}, -1, true},
		{"current-state missing", tangine.Backing{from}, -1, true},
	}
	for _, tt := range tests {
		got, ev := IsCurrentState(ctx, tt.backing)
		_, isErr := ev.(error)
		if got != tt.want || isErr != tt.wantErr || (!tt.wantErr && ev != nil) {
			t.Errorf("%s: got (%v, %v), want %v err=%v", tt.name, got, ev, tt.want, tt.wantErr)
		}
	}
}
