//ff:type feature=moderate type=model
//ff:what Funcs — the moderate package's TANGO-callable rules (IsVerifiedUser, ClassificationExceeds, ...)
package moderate

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGO documents may call from this package.
// Criteria inputs (classifier, min-score, min-posts) may also arrive as the
// typed Backing ClassifierSpec, TrustScoreSpec and MinPostsSpec.
var Funcs = toulmin.Registry{
	"ClassificationExceeds": {Fn: ClassificationExceeds, Usage: `
in:
  category: string
  threshold: float64
  body: string
  classifier: Classifier
`},
	"IsVerifiedUser": {Fn: IsVerifiedUser, Usage: `
in:
  verified: bool
`},
	"IsTrustedUser": {Fn: IsTrustedUser, Usage: `
in:
  trust-score: float64
  min-score: float64
`},
	"IsNewsContext": {Fn: IsNewsContext, Usage: `
in:
  channel-type: string
`},
	"IsEducational": {Fn: IsEducational, Usage: `
in:
  channel-type: string
`},
	"IsAdultChannel": {Fn: IsAdultChannel, Usage: `
in:
  age-gated: bool
`},
	"HasMinPosts": {Fn: HasMinPosts, Usage: `
in:
  post-count: int64
  min-posts: int64
`},
}
