//ff:func feature=feature type=rule control=sequence
//ff:what TestHasAttribute_Branches — no criterion and non-map attributes give -1 with evidence
package feature

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestHasAttribute_Branches(t *testing.T) {
	attrs := tangine.InSpec{Name: "attributes", Path: []string{"attributes"}}
	t.Run("NoCriterion", func(t *testing.T) {
		ctx := tangine.NewContext()
		ctx.Set("attributes", map[string]any{"plan": "pro"})
		got, ev := HasAttribute(ctx, tangine.Backing{attrs})
		if got != -1 || ev == nil {
			t.Errorf("got %v, %v, want -1 with error", got, ev)
		}
	})

	t.Run("NonMapAttributes", func(t *testing.T) {
		ctx := tangine.NewContext()
		ctx.Set("attributes", "not-a-map")
		got, ev := HasAttribute(ctx, tangine.Backing{attrs, &AttributeSpec{Key: "plan", Value: "pro"}})
		if got != -1 || ev == nil {
			t.Errorf("got %v, %v, want -1 with error", got, ev)
		}
	})
}
