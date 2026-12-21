//ff:func feature=feature type=rule control=sequence
//ff:what IsBetaUser — rule: 입력 beta 가 true 면 +1, 아니면 -1
package feature

import "github.com/tangine/tangine/go/pkg/tangine"

// IsBetaUser is a rule: +1 when the input beta is true, -1 otherwise. beta is
// optional — missing counts as false (evidence nil); a non-bool value is -1
// with the input error as evidence.
func IsBetaUser(ctx tangine.Context, backing tangine.Backing) (float64, any) {
	return flagEnabled(ctx, backing, "beta")
}
