//ff:func feature=feature type=util control=sequence
//ff:what flagEnabled — require a true boolean flag and preserve type errors
package feature

import "github.com/tangine/tangine/go/pkg/tangine"

func flagEnabled(ctx tangine.Context, backing tangine.Backing, key string) (float64, any) {
	enabled, err := tangine.OptArg[bool](ctx, backing, key)
	if err != nil {
		return -1, err
	}
	if !enabled {
		return -1, nil
	}
	return 1, nil
}
