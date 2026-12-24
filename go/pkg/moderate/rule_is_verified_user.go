//ff:func feature=moderate type=rule control=sequence
//ff:what IsVerifiedUser — rule: 입력 verified 가 true 면 +1, 아니면 -1
package moderate

import "github.com/tangine/tangine/go/pkg/tangine"

// IsVerifiedUser is a rule: +1 when the input verified is true, -1
// otherwise. verified is optional — missing counts as false (evidence nil); a
// non-bool value is -1 with the input error as evidence.
func IsVerifiedUser(ctx tangine.Context, backing tangine.Backing) (float64, any) {
	return matchesInput(ctx, backing, tangine.OptArg[bool], "verified", true)
}
