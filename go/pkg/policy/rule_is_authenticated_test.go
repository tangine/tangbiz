//ff:func feature=policy type=rule control=iteration dimension=1
//ff:what TestIsAuthenticatedRule — IsAuthenticated: user 있음 +1, nil·없음 -1 (InSpec 경로·리터럴)
package policy

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsAuthenticatedRule(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set("user", &testUser{ID: "u1"})
	ctx.Set("nobody", nil)
	tests := []struct {
		name    string
		backing tangine.Backing
		want    float64
	}{
		{"user from ctx path", tangine.Backing{tangine.InSpec{Name: "user", Path: []string{"user"}}}, 1},
		{"user literal", tangine.Backing{tangine.InSpec{Name: "user", Value: "alice"}}, 1},
		{"user nil", tangine.Backing{tangine.InSpec{Name: "user", Path: []string{"nobody"}}}, -1},
		{"user missing", nil, -1},
	}
	for _, tt := range tests {
		got, ev := IsAuthenticated(ctx, tt.backing)
		if got != tt.want || ev != nil {
			t.Errorf("%s: got (%v, %v), want (%v, nil)", tt.name, got, ev, tt.want)
		}
	}
}
