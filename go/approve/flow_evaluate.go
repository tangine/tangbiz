//ff:func feature=approve type=engine control=iteration dimension=1
//ff:what Evaluate: 전체 흐름 판정 (모든 단계 통과해야 승인)
package approve

// Evaluate runs all steps sequentially. All steps must pass (verdict > 0).
// Stops at the first failing step. Each independent claim is a separate step.
func (f *Flow) Evaluate(req *ApprovalRequest, ctxBuilder StepContextFunc) (*FlowResult, error) {
	result := &FlowResult{Approved: true}
	for _, step := range f.steps {
		stepCtx := ctxBuilder(step.Name)
		ctx := buildApproveContext(req, stepCtx)
		verdict, _, trace, err := step.Graph.EvaluateTrace(ctx)
		if err != nil {
			return nil, err
		}
		result.Steps = append(result.Steps, StepResult{
			Name:    step.Name,
			Verdict: verdict,
			Trace:   trace,
		})
		if verdict <= 0 {
			result.Approved = false
			return result, nil
		}
	}
	return result, nil
}
