//ff:func feature=feature type=rule control=sequence
//ff:what IsInternalStaff — rule: 입력 internal 이 true 면 +1, 아니면 -1
package feature

import "github.com/tangine/tangine/go/pkg/tangine"

// IsInternalStaff is a rule: +1 when the input internal is true, -1
// otherwise. internal is optional — missing counts as false (evidence nil); a
// non-bool value is -1 with the input error as evidence.
func IsInternalStaff(ctx tangine.Context, backing tangine.Backing) (float64, any) {
	return flagEnabled(ctx, backing, "internal")
}
