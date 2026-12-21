//ff:func feature=moderate type=rule control=sequence
//ff:what TestIsTrustedUserRule — trust-score vs TrustScoreSpec (by type) or input min-score; input errors are -1 with evidence
package moderate

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsTrustedUserRule(t *testing.T) {
	ctx := tangine.NewContext()
	score := func(v any) tangine.InSpec { return tangine.InSpec{Name: "trust-score", Value: v} }
	minIn := func(v any) tangine.InSpec { return tangine.InSpec{Name: "min-score", Value: v} }
	if v, ev := IsTrustedUser(ctx, tangine.Backing{score(0.9), &TrustScoreSpec{MinScore: 0.9}}); v != 1 || ev != nil {
		t.Fatalf("spec equal: %v, %v", v, ev)
	}
	if v, ev := IsTrustedUser(ctx, tangine.Backing{&TrustScoreSpec{MinScore: 0.9}, score(0.5), minIn(0.1)}); v != -1 || ev != nil {
		t.Fatalf("spec wins, below: %v, %v", v, ev)
	}
	if v, ev := IsTrustedUser(ctx, tangine.Backing{score(0.95), minIn(0.9)}); v != 1 || ev != nil {
		t.Fatalf("input above: %v, %v", v, ev)
	}
	if v, ev := IsTrustedUser(ctx, tangine.Backing{score(int64(0)), minIn(int64(1))}); v != -1 || ev != nil {
		t.Fatalf("int64 below: %v, %v", v, ev)
	}
	if v, ev := IsTrustedUser(ctx, tangine.Backing{score(0.95)}); v != -1 || ev == nil {
		t.Fatalf("no criterion: %v, %v", v, ev)
	}
	if v, ev := IsTrustedUser(ctx, tangine.Backing{score("high"), &TrustScoreSpec{MinScore: 0.9}}); v != -1 || ev == nil {
		t.Fatalf("non-number score: %v, %v", v, ev)
	}
}
