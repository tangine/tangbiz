//ff:func feature=policy type=rule control=sequence
//ff:what TestIsAuthenticated_UserUnset — covers IsAuthenticated when the "user" key is never set on the context
package policy

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsAuthenticated_UserUnset(t *testing.T) {
	ctx := tangine.NewContext()
	got, evidence := IsAuthenticated(ctx, tangine.Backing{tangine.InSpec{Name: "user", Path: []string{"user"}}})
	if got != -1 {
		t.Errorf("expected -1 when user key is unset, got %v", got)
	}
	if evidence != nil {
		t.Errorf("expected nil evidence, got %v", evidence)
	}
}
