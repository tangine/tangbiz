//ff:func feature=approve type=rule control=sequence
//ff:what IsUnderBudget — rule: 요청 금액(amount)이 잔여 예산(budget.Remaining) 이하면 +1, 아니면 -1
package approve

import (
	"fmt"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// IsUnderBudget is a rule: +1 when amount is at or below the budget's
// Remaining, -1 otherwise. amount may be float64, int64 (TANGDOWN literal) or
// int. A missing, mistyped or nil input is -1 with an error as evidence.
func IsUnderBudget(ctx tangine.Context, backing tangine.Backing) (float64, any) {
	amount, err := numArg(ctx, backing, "amount")
	if err != nil {
		return -1, err
	}
	b, err := tangine.Arg[*Budget](ctx, backing, "budget")
	if err != nil {
		return -1, err
	}
	if b == nil {
		return -1, fmt.Errorf("approve: input %q is nil", "budget")
	}
	if amount > b.Remaining {
		return -1, nil
	}
	return 1, nil
}
