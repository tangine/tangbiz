//ff:func feature=state type=rule control=sequence
//ff:what TestIsOwner_MissingKey — tests IsOwner when context keys are absent
package state

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsOwner_MissingKey(t *testing.T) {
	ctx := tangine.NewContext()
	backing := tangine.Backing{
		tangine.InSpec{Name: "user-id", Path: []string{"userID"}},
		tangine.InSpec{Name: "resource-owner-id", Path: []string{"resourceOwnerID"}},
	}
	got, evidence := IsOwner(ctx, backing)
	if got != -1 {
		t.Errorf("expected -1 when both keys are absent, got %v", got)
	}
	if _, ok := evidence.(error); !ok {
		t.Errorf("expected input error evidence, got %v", evidence)
	}
}
