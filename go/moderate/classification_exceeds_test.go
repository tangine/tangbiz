//ff:func feature=moderate type=rule control=sequence
//ff:what TestClassificationExceeds — runtime categories and thresholds
package moderate

import (
	"github.com/tangine/tangine/go/pkg/tangine"
	"math"
	"testing"
)

func TestClassificationExceeds(t *testing.T) {
	ctx := tangine.NewContext()
	ctx.Set("cutoff", 0.75)
	backing := tangine.Backing{
		tangine.InSpec{Name: "body", Value: "text"},
		&ClassifierSpec{Classifier: &mockClassifier{scores: map[string]float64{"custom": 0.75, "spam": 0.71}}},
		tangine.InSpec{Name: "category", Value: "custom"},
		tangine.InSpec{Name: "threshold", Path: []string{"cutoff"}},
	}
	if v, e := ClassificationExceeds(ctx, backing); v != -1 || e != 0.75 {
		t.Fatal(v, e)
	}
	spam := append(tangine.Backing{}, backing[:2]...)
	spam = append(spam, tangine.InSpec{Name: "category", Value: "spam"}, tangine.InSpec{Name: "threshold", Value: 0.7})
	if v, e := ClassificationExceeds(ctx, spam); v != 1 || e != 0.71 {
		t.Fatal(v, e)
	}
	ctx.Set("cutoff", 0.74)
	if v, e := ClassificationExceeds(ctx, backing); v != 1 || e != 0.75 {
		t.Fatal(v, e)
	}
	if v, e := ClassificationExceeds(ctx, backing[:3]); v != -1 || e == nil {
		t.Fatal(v, e)
	}
	if v, e := ClassificationExceeds(ctx, backing[:2]); v != -1 || e == nil {
		t.Fatal(v, e)
	}

	ctx.Set("cutoff", int64(0))
	if v, e := ClassificationExceeds(ctx, backing); v != 1 || e != 0.75 {
		t.Fatal(v, e)
	}
	ctx.Set("cutoff", math.NaN())
	if v, e := ClassificationExceeds(ctx, backing); v != -1 || e == nil {
		t.Fatal(v, e)
	}
	ctx.Set("cutoff", 0)
	backing[1] = &ClassifierSpec{Classifier: &mockClassifier{scores: map[string]float64{"custom": math.NaN()}}}
	if v, e := ClassificationExceeds(ctx, backing); v != -1 || e == nil {
		t.Fatal(v, e)
	}
}
