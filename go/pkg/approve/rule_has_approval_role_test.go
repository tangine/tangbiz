//ff:func feature=approve type=rule control=iteration dimension=1
//ff:what TestHasApprovalRoleInputs — HasApprovalRole의 입력 오류·ApproverSpec 경로·role 입력 경로
package approve

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// TestHasApprovalRoleInputs covers every branch of HasApprovalRole: a
// missing approver-role, the criterion from a typed *ApproverSpec (match and
// mismatch), the criterion from the role input (match, mismatch, missing),
// and approver-role read from a ctx path.
func TestHasApprovalRoleInputs(t *testing.T) {
	have := tangine.InSpec{Name: "approver-role", Value: "finance"}
	cases := []struct {
		name    string
		backing tangine.Backing
		want    float64
		wantErr bool
	}{
		{"missing approver-role", tangine.Backing{&ApproverSpec{Role: "finance"}}, -1, true},
		{"spec match", tangine.Backing{have, &ApproverSpec{Role: "finance"}}, 1, false},
		{"spec mismatch", tangine.Backing{have, &ApproverSpec{Role: "manager"}}, -1, false},
		{"role input match", tangine.Backing{have, tangine.InSpec{Name: "role", Value: "finance"}}, 1, false},
		{"role input mismatch", tangine.Backing{have, tangine.InSpec{Name: "role", Value: "ceo"}}, -1, false},
		{"role input missing", tangine.Backing{have}, -1, true},
		{"approver-role from ctx path", tangine.Backing{
			tangine.InSpec{Name: "approver-role", Path: []string{"approverRole"}},
			&ApproverSpec{Role: "manager"},
		}, 1, false},
	}
	ctx := tangine.NewContext()
	ctx.Set("approverRole", "manager")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ev := HasApprovalRole(ctx, c.backing)
			if _, isErr := ev.(error); got != c.want || isErr != c.wantErr {
				t.Errorf("got %v, %v; want %v (wantErr %v)", got, ev, c.want, c.wantErr)
			}
		})
	}
}
