//ff:func feature=price type=rule control=iteration dimension=1
//ff:what TestIsBulkOrder — tests IsBulkOrder rule
package price

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsBulkOrder(t *testing.T) {
	qty := tangine.InSpec{Name: "quantity", Path: []string{"quantity"}}
	tests := []struct {
		name string
		qty  int
		min  int
		want float64
	}{
		{"bulk", 100, 50, 1},
		{"equal", 50, 50, 1},
		{"not bulk", 10, 50, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tangine.NewContext()
			ctx.Set("quantity", tt.qty)
			got, _ := IsBulkOrder(ctx, tangine.Backing{qty, &BulkOrderSpec{MinQuantity: tt.min}})
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
