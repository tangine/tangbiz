//ff:func feature=policy type=util control=iteration dimension=1
//ff:what TestTypedNilUser — nil *T 사용자는 인증·역할·소유자 판정에서 미인증이고, 값이 있는 사용자는 그대로 통과한다
package policy

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestTypedNilUser(t *testing.T) {
	var nilClaims *nilUserClaims
	var nilMap map[string]any
	in := func(name string, v any) tangine.InSpec { return tangine.InSpec{Name: name, Value: v} }
	for _, user := range []any{nilClaims, nilMap} {
		ctx := tangine.NewContext()
		if v, _ := IsAuthenticated(ctx, tangine.Backing{in("user", user)}); v != -1 {
			t.Errorf("IsAuthenticated(%T nil) = %v", user, v)
		}
		if v, _ := IsInRole(ctx, tangine.Backing{in("user", user), in("user-role", "admin"), in("role", "admin")}); v != -1 {
			t.Errorf("IsInRole(%T nil) = %v", user, v)
		}
		if v, _ := IsOwner(ctx, tangine.Backing{in("user", user), in("user-id", "1"), in("resource-owner", "1")}); v != -1 {
			t.Errorf("IsOwner(%T nil) = %v", user, v)
		}
	}
	ctx := tangine.NewContext()
	real := &nilUserClaims{ID: "1"}
	if v, _ := IsAuthenticated(ctx, tangine.Backing{in("user", real)}); v != 1 {
		t.Errorf("IsAuthenticated(real) = %v", v)
	}
	if v, _ := IsOwner(ctx, tangine.Backing{in("user", real), in("user-id", "1"), in("resource-owner", "1")}); v != 1 {
		t.Errorf("IsOwner(real) = %v", v)
	}
	if !isNilValue(nil) || isNilValue(0) {
		t.Error("isNilValue on untyped nil / non-nillable")
	}
}
