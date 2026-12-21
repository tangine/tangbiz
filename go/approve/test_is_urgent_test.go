//ff:func feature=approve type=rule control=iteration dimension=1
//ff:what TestIsUrgent — tests IsUrgent rule
package approve

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsUrgent(t *testing.T) {
	tests := []struct {
		name string
		meta map[string]any
		want float64
	}{
		{"urgent", map[string]any{"urgent": true}, 1},
		{"not urgent", map[string]any{}, -1},
		{"nil meta", nil, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tangine.NewContext()
			ctx.Set("requestMetadata", tt.meta)
			in := tangine.InSpec{Name: "request-metadata", Path: []string{"requestMetadata"}}
			got, _ := IsUrgent(ctx, tangine.Backing{in})
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
