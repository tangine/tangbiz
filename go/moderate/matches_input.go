//ff:func feature=moderate type=util control=sequence
//ff:what matchesInput — compare a typed input using the required or optional reader
package moderate

import "github.com/tangine/tangine/go/pkg/tangine"

func matchesInput[T comparable](ctx tangine.Context, backing tangine.Backing, read func(tangine.Context, tangine.Backing, string) (T, error), key string, expected T) (float64, any) {
	value, err := read(ctx, backing, key)
	if err != nil {
		return -1, err
	}
	if value != expected {
		return -1, nil
	}
	return 1, nil
}
