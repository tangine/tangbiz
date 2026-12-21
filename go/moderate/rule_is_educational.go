//ff:func feature=moderate type=rule control=sequence
//ff:what IsEducational — rule: 입력 channel-type 이 "education" 이면 +1, 아니면 -1
package moderate

import "github.com/tangine/tangine/go/pkg/tangine"

// IsEducational is a rule: +1 when the input channel-type is "education", -1
// otherwise. A missing or non-string channel-type is -1 with the input error
// as evidence.
func IsEducational(ctx tangine.Context, backing tangine.Backing) (float64, any) {
	return matchesInput(ctx, backing, tangine.Arg[string], "channel-type", "education")
}
