//ff:func feature=policy type=rule control=iteration dimension=1
//ff:what TestIsInRoleRule — IsInRole: RoleSpec·in role 두 경로, user 없음, 입력 오류
package policy

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsInRoleRule(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set("user", &testUser{ID: "u1", Role: "admin"})
	ctx.Set("role", "admin")
	user := tangine.InSpec{Name: "user", Path: []string{"user"}}
	userRole := tangine.InSpec{Name: "user-role", Path: []string{"role"}}
	tests := []struct {
		name    string
		backing tangine.Backing
		want    float64
		wantErr bool
	}{
		{"RoleSpec match", tangine.Backing{user, userRole, &RoleSpec{Role: "admin"}}, 1, false},
		{"RoleSpec mismatch", tangine.Backing{&RoleSpec{Role: "editor"}, user, userRole}, -1, false},
		{"RoleSpec wins over in role", tangine.Backing{user, userRole, tangine.InSpec{Name: "role", Value: "editor"}, &RoleSpec{Role: "admin"}}, 1, false},
		{"in role match", tangine.Backing{user, userRole, tangine.InSpec{Name: "role", Value: "admin"}}, 1, false},
		{"in role mismatch", tangine.Backing{user, userRole, tangine.InSpec{Name: "role", Value: "editor"}}, -1, false},
		{"no user", tangine.Backing{userRole, &RoleSpec{Role: "admin"}}, -1, false},
		{"user-role missing", tangine.Backing{user, &RoleSpec{Role: "admin"}}, -1, true},
		{"role missing", tangine.Backing{user, userRole}, -1, true},
		{"role wrong type", tangine.Backing{user, userRole, tangine.InSpec{Name: "role", Value: true}}, -1, true},
		{"role number vs name", tangine.Backing{user, userRole, tangine.InSpec{Name: "role", Value: int64(1)}}, -1, false},
	}
	for _, tt := range tests {
		got, ev := IsInRole(ctx, tt.backing)
		_, isErr := ev.(error)
		if got != tt.want || isErr != tt.wantErr || (!tt.wantErr && ev != nil) {
			t.Errorf("%s: got (%v, %v), want %v err=%v", tt.name, got, ev, tt.want, tt.wantErr)
		}
	}
}
