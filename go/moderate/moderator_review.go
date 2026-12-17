//ff:func feature=moderate type=engine control=sequence
//ff:what Review: 콘텐츠 모더레이션 판정
package moderate

// Review evaluates the content and returns a ReviewResult.
// verdict > 0.3 → allow, 0 < verdict <= 0.3 → flag, verdict <= 0 → block.
func (m *Moderator) Review(content *Content, cctx *ContentContext) (*ReviewResult, error) {
	ctx := buildModerateContext(content, cctx)
	verdict, _, trace, err := m.graph.EvaluateTrace(ctx)
	if err != nil {
		return nil, err
	}
	var action Action
	switch {
	case verdict > 0.3:
		action = ActionAllow
	case verdict > 0:
		action = ActionFlag
	default:
		action = ActionBlock
	}
	return &ReviewResult{
		Allowed: action == ActionAllow,
		Verdict: verdict,
		Action:  action,
		Trace:   trace,
	}, nil
}
