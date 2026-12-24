//ff:func feature=moderate type=util control=sequence
//ff:what TestClassify — classify scores body with ClassifierSpec (by type) or input classifier; missing body/classifier and nil classifier are errors
package moderate

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestClassify(t *testing.T) {
	ctx := tangine.NewContext()
	mc := &mockClassifier{scores: map[string]float64{"spam": 0.9}}
	body := tangine.InSpec{Name: "body", Value: "buy now"}
	if got, err := classify(ctx, tangine.Backing{body, &ClassifierSpec{Classifier: mc}}, "spam"); err != nil || got != 0.9 {
		t.Fatalf("spec: %v, %v", got, err)
	}
	if got, err := classify(ctx, tangine.Backing{tangine.InSpec{Name: "classifier", Value: mc}, body}, "nsfw"); err != nil || got != 0 {
		t.Fatalf("input: %v, %v", got, err)
	}
	if _, err := classify(ctx, tangine.Backing{body}, "spam"); err == nil {
		t.Fatal("no classifier: want error")
	}
	if _, err := classify(ctx, tangine.Backing{body, tangine.InSpec{Name: "classifier", Value: nil}}, "spam"); err == nil {
		t.Fatal("nil classifier: want error")
	}
	if _, err := classify(ctx, tangine.Backing{body, &ClassifierSpec{}}, "spam"); err == nil {
		t.Fatal("nil ClassifierSpec.Classifier: want error")
	}
	if _, err := classify(ctx, tangine.Backing{&ClassifierSpec{Classifier: mc}}, "spam"); err == nil {
		t.Fatal("no body: want error")
	}
}
