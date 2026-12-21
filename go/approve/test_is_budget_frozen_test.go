//ff:func feature=approve type=rule control=iteration dimension=1
//ff:what TestIsBudgetFrozen — tests IsBudgetFrozen rule
package approve

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsBudgetFrozen(t *testing.T) {
	tests := []struct {
		name   string
		frozen bool
		want   float64
	}{
		{"frozen", true, 1},
		{"not frozen", false, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tangine.NewContext()
			ctx.Set("budget", &Budget{Frozen: tt.frozen})
			in := tangine.InSpec{Name: "budget", Path: []string{"budget"}}
			got, _ := IsBudgetFrozen(ctx, tangine.Backing{in})
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
