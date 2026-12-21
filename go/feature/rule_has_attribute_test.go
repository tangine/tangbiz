//ff:func feature=feature type=rule control=sequence
//ff:what TestHasAttributeRule — attributes[key]==value via AttributeSpec (by type) or inputs key/value; input errors are -1 with evidence
package feature

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestHasAttributeRule(t *testing.T) {
	ctx := tangine.NewContext()
	attrs := tangine.InSpec{Name: "attributes", Value: map[string]any{"plan": "pro"}}
	key := func(v any) tangine.InSpec { return tangine.InSpec{Name: "key", Value: v} }
	value := tangine.InSpec{Name: "value", Value: "pro"}
	if v, ev := HasAttribute(ctx, tangine.Backing{attrs, &AttributeSpec{Key: "plan", Value: "pro"}}); v != 1 || ev != nil {
		t.Fatalf("spec match: %v, %v", v, ev)
	}
	if v, ev := HasAttribute(ctx, tangine.Backing{&AttributeSpec{Key: "plan", Value: "free"}, attrs}); v != -1 || ev != nil {
		t.Fatalf("spec mismatch: %v, %v", v, ev)
	}
	if v, ev := HasAttribute(ctx, tangine.Backing{attrs, key("plan"), value}); v != 1 || ev != nil {
		t.Fatalf("input match: %v, %v", v, ev)
	}
	if v, ev := HasAttribute(ctx, tangine.Backing{attrs, key("tier"), value}); v != -1 || ev != nil {
		t.Fatalf("missing key: %v, %v", v, ev)
	}
	if v, ev := HasAttribute(ctx, tangine.Backing{attrs, value}); v != -1 || ev == nil {
		t.Fatalf("no key: %v, %v", v, ev)
	}
	if v, ev := HasAttribute(ctx, tangine.Backing{attrs, key("plan")}); v != -1 || ev == nil {
		t.Fatalf("no value: %v, %v", v, ev)
	}
	notMap := tangine.InSpec{Name: "attributes", Value: "not-a-map"}
	if v, ev := HasAttribute(ctx, tangine.Backing{notMap, &AttributeSpec{Key: "plan", Value: "pro"}}); v != -1 || ev == nil {
		t.Fatalf("non-map attributes: %v, %v", v, ev)
	}
}
