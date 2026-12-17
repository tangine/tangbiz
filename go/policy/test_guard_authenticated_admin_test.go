//ff:func feature=policy type=engine control=sequence
//ff:what TestGuard_AuthenticatedAdmin — tests Guard allows authenticated admin
package policy

import (
	"net/http/httptest"
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestGuard_AuthenticatedAdmin(t *testing.T) {
	g := toulmin.NewGraph("test:admin")
	claim := g.Rule(IsAuthenticated).With(toulmin.InSpec{Name: "user", Path: []string{"user"}})
	g.Except(func(ctx toulmin.Context, b toulmin.Backing) (float64, any) { v, e := IsInRole(ctx, b); return -v, e }).With(&RoleSpec{Role: "admin"}).
		With(toulmin.InSpec{Name: "user", Path: []string{"user"}}).
		With(toulmin.InSpec{Name: "user-role", Path: []string{"role"}}).Attacks(claim)

	handler := Guard(g, buildTestCtxFn(&testUser{ID: "u1", Role: "admin"}, "10.0.0.1", nil))(okHandler)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/admin", nil)
	handler.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("expected 200, got %d", w.Code)
	}
}
