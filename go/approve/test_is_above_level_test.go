//ff:func feature=approve type=rule control=iteration dimension=1
//ff:what TestIsAboveLevel — tests IsAboveLevel rule
package approve

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsAboveLevel(t *testing.T) {
	tests := []struct {
		name  string
		level int
		min   int
		want  float64
	}{
		{"above", 5, 3, 1},
		{"equal", 3, 3, 1},
		{"below", 2, 3, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ab := &ApproverSpec{Level: tt.min}
			ctx := tangine.NewContext()
			ctx.Set("approverLevel", tt.level)
			in := tangine.InSpec{Name: "approver-level", Path: []string{"approverLevel"}}
			got, _ := IsAboveLevel(ctx, tangine.Backing{in, ab})
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
