//ff:func feature=policy type=rule control=iteration dimension=1
//ff:what TestIsOwnerRule — IsOwner: 소유자 +1, 다른 사람·user 없음 -1, 입력 오류
package policy

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestIsOwnerRule(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set("user", &testUser{ID: "u1"})
	ctx.Set("userID", "u1")
	ctx.Set("resourceOwner", "u1")
	ctx.Set("otherOwner", "u2")
	user := tangine.InSpec{Name: "user", Path: []string{"user"}}
	userID := tangine.InSpec{Name: "user-id", Path: []string{"userID"}}
	owner := tangine.InSpec{Name: "resource-owner", Path: []string{"resourceOwner"}}
	other := tangine.InSpec{Name: "resource-owner", Path: []string{"otherOwner"}}
	tests := []struct {
		name    string
		backing tangine.Backing
		want    float64
		wantErr bool
	}{
		{"owner", tangine.Backing{&OwnerSpec{}, user, userID, owner}, 1, false},
		{"not owner", tangine.Backing{user, userID, other}, -1, false},
		{"no user", tangine.Backing{userID, owner}, -1, false},
		{"user-id missing", tangine.Backing{user, owner}, -1, true},
		{"resource-owner missing", tangine.Backing{user, userID}, -1, true},
	}
	for _, tt := range tests {
		got, ev := IsOwner(ctx, tt.backing)
		_, isErr := ev.(error)
		if got != tt.want || isErr != tt.wantErr || (!tt.wantErr && ev != nil) {
			t.Errorf("%s: got (%v, %v), want %v err=%v", tt.name, got, ev, tt.want, tt.wantErr)
		}
	}
}
