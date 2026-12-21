//ff:func feature=moderate type=rule control=sequence
//ff:what IsAdultChannel — rule: 입력 age-gated 가 true 면 +1, 아니면 -1
package moderate

import "github.com/tangine/tangine/go/pkg/tangine"

// IsAdultChannel is a rule: +1 when the input age-gated is true, -1
// otherwise. age-gated is optional — missing counts as false (evidence nil);
// a non-bool value is -1 with the input error as evidence.
func IsAdultChannel(ctx tangine.Context, backing tangine.Backing) (float64, any) {
	return matchesInput(ctx, backing, tangine.OptArg[bool], "age-gated", true)
}
