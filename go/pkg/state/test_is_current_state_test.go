//ff:func feature=state type=rule control=iteration dimension=1
//ff:what TestIsCurrentState — tests IsCurrentState rule
package state

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsCurrentState(t *testing.T) {
	backing := tangine.Backing{
		tangine.InSpec{Name: "from", Path: []string{"from"}},
		tangine.InSpec{Name: "current-state", Path: []string{"currentState"}},
	}
	tests := []struct {
		name    string
		from    string
		current string
		want    float64
	}{
		{"match", "pending", "pending", 1},
		{"mismatch", "pending", "accepted", -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tangine.NewContext()
			ctx.Set("from", tt.from)
			ctx.Set("currentState", tt.current)
			got, _ := IsCurrentState(ctx, backing)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
