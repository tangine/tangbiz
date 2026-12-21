//ff:func feature=moderate type=rule control=sequence
//ff:what HasMinPosts — rule: 입력 post-count 가 기준 수(MinPostsSpec 또는 입력 min-posts) 이상이면 +1, 아니면 -1
package moderate

import "github.com/tangine/tangine/go/pkg/tangine"

// HasMinPosts is a rule: +1 when the input post-count is at least the
// minimum post count, -1 otherwise. The minimum comes from a *MinPostsSpec
// anywhere in backing (TANGDOWN 기준 clause or Go .With); without one it is the
// input min-posts (also accepted as the typed Spec MinPostsSpec). Both
// numbers accept int64 (TANGDOWN literals), int or float64. A missing or
// mistyped input is -1 with the input error as evidence.
func HasMinPosts(ctx tangine.Context, backing tangine.Backing) (float64, any) {
	return meetsMinimum(ctx, backing, "post-count", "min-posts", func(s *MinPostsSpec) float64 { return float64(s.MinPosts) })
}
