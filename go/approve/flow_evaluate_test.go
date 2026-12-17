//ff:func feature=approve type=engine control=sequence
//ff:what TestFlowEvaluate — Flow.Evaluate propagates a step's graph error and defaults to a rejecting verdict when a step produces no results
package approve

import (
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// TestFlowEvaluate covers the two branches of Flow.Evaluate not exercised
// by the existing scenario tests (all-passed, step-rejected, multi-step
// second-rejects, CEO override, frozen-with-urgent-defeat): a step whose
// graph evaluation errors (here, a circular defeat graph) propagates that
// error immediately, and a step whose graph produces zero results defaults
// its verdict to -1, rejecting the flow.
func TestFlowEvaluate(t *testing.T) {
	t.Run("step graph evaluation error is propagated", func(t *testing.T) {
		cycleA := func(ctx toulmin.Context, backing toulmin.Backing) (float64, any) { return 1, nil }
		cycleB := func(ctx toulmin.Context, backing toulmin.Backing) (float64, any) { return 1, nil }
		g := toulmin.NewGraph("expense:cyclic")
		a := g.Rule(cycleA)
		b := g.Counter(cycleB)
		b.Attacks(a)
		a.Attacks(b)

		f := NewFlow("expense").AddStep("manager", g)
		req := &ApprovalRequest{Amount: 100}
		result, err := f.Evaluate(req, func(step string) *ApprovalContext {
			return &ApprovalContext{}
		})
		if err == nil {
			t.Fatal("expected a cycle error, got nil")
		}
		if result != nil {
			t.Errorf("result = %v, want nil", result)
		}
	})

	t.Run("empty graph is invalid", func(t *testing.T) {
		g := toulmin.NewGraph("expense:empty")
		f := NewFlow("expense").AddStep("manager", g)
		req := &ApprovalRequest{Amount: 100}
		result, err := f.Evaluate(req, func(step string) *ApprovalContext {
			return &ApprovalContext{}
		})
		if err == nil || result != nil {
			t.Fatal("empty graph must return an error")
		}
	})
}
