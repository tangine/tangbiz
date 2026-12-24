//ff:func feature=moderate type=rule control=sequence
//ff:what IsTrustedUser — rule: 입력 trust-score 가 기준 점수(TrustScoreSpec 또는 입력 min-score) 이상이면 +1, 아니면 -1
package moderate

import "github.com/tangine/tangine/go/pkg/tangine"

// IsTrustedUser is a rule: +1 when the input trust-score is at least the
// minimum score, -1 otherwise. The minimum comes from a *TrustScoreSpec
// anywhere in backing (TANGDOWN 기준 clause or Go .With); without one it is the
// input min-score (also accepted as the typed Spec TrustScoreSpec). Both
// numbers accept float64, int64 or int. A missing or mistyped input is -1
// with the input error as evidence.
func IsTrustedUser(ctx tangine.Context, backing tangine.Backing) (float64, any) {
	return meetsMinimum(ctx, backing, "trust-score", "min-score", func(s *TrustScoreSpec) float64 { return s.MinScore })
}
