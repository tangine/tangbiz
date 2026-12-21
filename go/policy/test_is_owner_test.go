//ff:func feature=policy type=rule control=iteration dimension=1
//ff:what TestIsOwner — tests IsOwner rule
package policy

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsOwner(t *testing.T) {
	backing := tangine.Backing{
		&OwnerSpec{},
		tangine.InSpec{Name: "user", Path: []string{"user"}},
		tangine.InSpec{Name: "user-id", Path: []string{"userID"}},
		tangine.InSpec{Name: "resource-owner", Path: []string{"resourceOwner"}},
	}
	tests := []struct {
		name          string
		user          any
		userID        string
		resourceOwner string
		want          float64
	}{
		{"owner", &testUser{ID: "u1"}, "u1", "u1", 1},
		{"not owner", &testUser{ID: "u1"}, "u1", "u2", -1},
		{"nil user", nil, "", "u1", -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tangine.NewContext()
			ctx.Set("user", tt.user)
			ctx.Set("userID", tt.userID)
			ctx.Set("resourceOwner", tt.resourceOwner)
			got, _ := IsOwner(ctx, backing)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
