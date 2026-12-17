//ff:func feature=moderate type=rule control=sequence
//ff:what ClassificationExceeds — compare the selected classifier score against its strict threshold
package moderate

import (
	"fmt"
	"math"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// ClassificationExceeds compares one category score with the threshold supplied by the case.
func ClassificationExceeds(ctx toulmin.Context, backing toulmin.Backing) (float64, any) {
	category, err := toulmin.Arg[string](ctx, backing, "category")
	if err != nil {
		return -1, err
	}
	threshold, err := argNum(ctx, backing, "threshold")
	if err != nil {
		return -1, err
	}
	score, err := classify(ctx, backing, category)
	if err != nil {
		return -1, err
	}
	if math.IsNaN(score) || math.IsInf(score, 0) {
		return -1, fmt.Errorf("moderate: invalid score for %s", category)
	}
	if score <= threshold {
		return -1, score
	}
	return 1, score
}
