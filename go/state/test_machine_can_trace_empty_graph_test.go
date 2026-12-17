//ff:func feature=state type=engine control=sequence
//ff:what TestMachine_CanTrace_EmptyGraph — tests CanTrace returns -1 verdict with no trace when graph has no rules
package state

import (
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestMachine_CanTrace_EmptyGraph(t *testing.T) {
	m := NewMachine()

	g := toulmin.NewGraph("proposal:accept")
	// no rules registered on g

	m.Add("pending", "accept", "accepted", g)

	req := &TransitionRequest{From: "pending", To: "accepted", Event: "accept"}
	ctx := &TransitionContext{CurrentState: "pending"}

	result, err := m.CanTrace(req, ctx)
	if err == nil || result != nil {
		t.Fatal("empty graph must return an error")
	}
}
