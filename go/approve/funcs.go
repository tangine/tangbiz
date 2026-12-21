//ff:type feature=approve type=model
//ff:what Funcs — approve 패키지의 TANGDOWN 호출 함수 (결재 rule)
package approve

import "github.com/tangine/tangine/go/pkg/tangine"

// Funcs lists the functions TANGDOWN documents may call from this package.
// role and level are also taken from a typed *ApproverSpec, max from a typed
// *ThresholdSpec, when one is attached.
var Funcs = tangine.Registry{
	"HasApprovalRole": {Fn: HasApprovalRole, Usage: `
in:
  approver-role: string
  role: string
`},
	"IsAboveLevel": {Fn: IsAboveLevel, Usage: `
in:
  approver-level: int64
  level: int64
`},
	"IsBudgetFrozen": {Fn: IsBudgetFrozen, Usage: `
in:
  budget: "*Budget"
`},
	"IsDirectManager": {Fn: IsDirectManager, Usage: `
in:
  org-tree: OrgTree
  approver-id: string
  requester-id: string
`},
	"IsSmallAmount": {Fn: IsSmallAmount, Usage: `
in:
  amount: float64
  max: float64
`},
	"IsUnderBudget": {Fn: IsUnderBudget, Usage: `
in:
  amount: float64
  budget: "*Budget"
`},
	"IsUrgent": {Fn: IsUrgent, Usage: `
in:
  request-metadata: map[string]any
`},
}
