//ff:func feature=moderate type=rule control=sequence
//ff:what IsNewsContext — rule: 입력 channel-type 이 "news" 이면 +1, 아니면 -1
package moderate

import "github.com/tangine/tangine/go/pkg/tangine"

// IsNewsContext is a rule: +1 when the input channel-type is "news", -1
// otherwise. A missing or non-string channel-type is -1 with the input error
// as evidence.
func IsNewsContext(ctx tangine.Context, backing tangine.Backing) (float64, any) {
	return matchesInput(ctx, backing, tangine.Arg[string], "channel-type", "news")
}
