//ff:func feature=policy type=rule control=sequence
//ff:what TestIsInRole_EmptyBacking — covers IsInRole with no role criterion (neither RoleSpec nor input role)
package policy

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsInRole_EmptyBacking(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set("user", &testUser{Role: "admin"})
	ctx.Set("role", "admin")

	backing := tangine.Backing{
		tangine.InSpec{Name: "user", Path: []string{"user"}},
		tangine.InSpec{Name: "user-role", Path: []string{"role"}},
	}
	got, evidence := IsInRole(ctx, backing)
	if got != -1 {
		t.Errorf("expected -1 without a role criterion, got %v", got)
	}
	if _, ok := evidence.(error); !ok {
		t.Errorf("expected input error evidence, got %v", evidence)
	}
}
