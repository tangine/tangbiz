//ff:func feature=moderate type=util control=iteration dimension=1
//ff:what specOf — finds the first Spec of type T in backing by type, not by position
package moderate

import "github.com/tangine/tangine/go/pkg/tangine"

// specOf returns the first element of backing whose dynamic type is T, so a
// typed criterion Spec (e.g. *TrustScoreSpec) is found wherever it sits among
// InSpecs. ok is false when backing holds none.
func specOf[T tangine.Spec](backing tangine.Backing) (T, bool) {
	for _, sp := range backing {
		if t, ok := sp.(T); ok {
			return t, true
		}
	}
	var zero T
	return zero, false
}
