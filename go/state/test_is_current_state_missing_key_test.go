//ff:func feature=state type=rule control=sequence
//ff:what TestIsCurrentState_MissingKey — tests IsCurrentState when context keys are absent
package state

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsCurrentState_MissingKey(t *testing.T) {
	ctx := tangine.NewContext()
	backing := tangine.Backing{
		tangine.InSpec{Name: "from", Path: []string{"from"}},
		tangine.InSpec{Name: "current-state", Path: []string{"currentState"}},
	}
	got, evidence := IsCurrentState(ctx, backing)
	if got != -1 {
		t.Errorf("expected -1 when both keys are absent, got %v", got)
	}
	if _, ok := evidence.(error); !ok {
		t.Errorf("expected input error evidence, got %v", evidence)
	}
}
