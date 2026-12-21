//ff:func feature=approve type=rule control=sequence
//ff:what IsDirectManager — rule: 결재자(approver-id)가 요청자(requester-id)의 직속 상위자면 +1, 아니면 -1
package approve

import "github.com/tangine/tangine/go/pkg/tangine"

// IsDirectManager is a rule: +1 when org-tree reports approver-id as the
// direct manager of requester-id, -1 otherwise. A missing, mistyped or nil
// input is -1 with an error as evidence.
func IsDirectManager(ctx tangine.Context, backing tangine.Backing) (float64, any) {
	tree, err := tangine.Arg[OrgTree](ctx, backing, "org-tree")
	if err != nil {
		return -1, err
	}
	approverID, err := tangine.Arg[string](ctx, backing, "approver-id")
	if err != nil {
		return -1, err
	}
	requesterID, err := tangine.Arg[string](ctx, backing, "requester-id")
	if err != nil {
		return -1, err
	}
	if !tree.IsDirectManager(approverID, requesterID) {
		return -1, nil
	}
	return 1, nil
}
