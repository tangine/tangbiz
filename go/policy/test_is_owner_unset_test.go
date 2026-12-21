//ff:func feature=policy type=rule control=sequence
//ff:what TestIsOwner_UserUnset — covers IsOwner when the "user" key is never set on the context
package policy

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsOwner_UserUnset(t *testing.T) {
	ctx := tangine.NewContext()
	got, evidence := IsOwner(ctx, tangine.Backing{&OwnerSpec{}, tangine.InSpec{Name: "user", Path: []string{"user"}}})
	if got != -1 {
		t.Errorf("expected -1 when user key is unset, got %v", got)
	}
	if evidence != nil {
		t.Errorf("expected nil evidence, got %v", evidence)
	}
}
