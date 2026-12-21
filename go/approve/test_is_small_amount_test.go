//ff:func feature=approve type=rule control=iteration dimension=1
//ff:what TestIsSmallAmount — tests IsSmallAmount rule
package approve

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsSmallAmount(t *testing.T) {
	tests := []struct {
		name      string
		amount    float64
		threshold float64
		want      float64
	}{
		{"small", 5000, 10000, 1},
		{"equal", 10000, 10000, 1},
		{"large", 15000, 10000, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tangine.NewContext()
			ctx.Set("amount", tt.amount)
			in := tangine.InSpec{Name: "amount", Path: []string{"amount"}}
			got, _ := IsSmallAmount(ctx, tangine.Backing{in, &ThresholdSpec{Max: tt.threshold}})
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
