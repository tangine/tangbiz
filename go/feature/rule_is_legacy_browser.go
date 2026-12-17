//ff:func feature=feature type=rule control=sequence
//ff:what IsLegacyBrowser — rule: 입력 legacy-browser 가 true 면 +1, 아니면 -1
package feature

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// IsLegacyBrowser is a rule: +1 when the input legacy-browser is true, -1
// otherwise. legacy-browser is optional — missing counts as false (evidence
// nil); a non-bool value is -1 with the input error as evidence.
func IsLegacyBrowser(ctx toulmin.Context, backing toulmin.Backing) (float64, any) {
	return flagEnabled(ctx, backing, "legacy-browser")
}
