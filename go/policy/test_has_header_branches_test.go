//ff:func feature=policy type=rule control=sequence
//ff:what TestHasHeader_Branches — covers missing header name, headers type-assertion failure, and missing headers branches of HasHeader
package policy

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestHasHeader_Branches(t *testing.T) {
	headers := tangine.InSpec{Name: "headers", Path: []string{"headers"}}

	t.Run("no header name", func(t *testing.T) {
		ctx := tangine.NewContext()
		ctx.Set("headers", map[string]string{"X-Internal-Token": "secret"})

		got, evidence := HasHeader(ctx, tangine.Backing{headers})
		if got != -1 {
			t.Errorf("expected -1 without a header name, got %v", got)
		}
		if _, ok := evidence.(error); !ok {
			t.Errorf("expected input error evidence, got %v", evidence)
		}
	})

	t.Run("headers wrong type", func(t *testing.T) {
		ctx := tangine.NewContext()
		ctx.Set("headers", "not-a-map")

		got, _ := HasHeader(ctx, tangine.Backing{headers, &HeaderSpec{Header: "X-Internal-Token"}})
		if got != -1 {
			t.Errorf("expected -1 when headers is not a map[string]string, got %v", got)
		}
	})

	t.Run("headers missing", func(t *testing.T) {
		ctx := tangine.NewContext()

		got, _ := HasHeader(ctx, tangine.Backing{headers, &HeaderSpec{Header: "X-Internal-Token"}})
		if got != -1 {
			t.Errorf("expected -1 when headers is unset, got %v", got)
		}
	})
}
