package bizdemo

import (
	"testing"

	"github.com/tangine/tangbiz/go/pkg/approve"
	"github.com/tangine/tangbiz/go/pkg/price"
	service "github.com/tangine/tangstd/go/pkg/errors"
	"github.com/tangine/tangweb/go/pkg/response"
	tm "github.com/tangine/tangine/go/pkg/tangine"
)

func TestPriceOrder(t *testing.T) {
	c := tm.NewContext()
	c.Set("base", 100000.)
	c.Set("coupons", []price.Coupon{{Code: "A"}})
	c.Set("promotions", []price.Promotion{{Name: "bf", Active: true}})
	for _, tc := range []struct {
		name                  string
		coupon, member, promo price.DiscountSpec
		blocked               bool
		cap, want             float64
		count                 int
	}{
		{"base", price.DiscountSpec{Fixed: 80000}, price.DiscountSpec{}, price.DiscountSpec{Name: "bf", Fixed: 80000}, false, 0, 100000, 2},
		{"defeated", price.DiscountSpec{Rate: .1}, price.DiscountSpec{Fixed: 1000}, price.DiscountSpec{}, true, 0, 1000, 1},
		{"list", price.DiscountSpec{Rate: .1}, price.DiscountSpec{Rate: .05}, price.DiscountSpec{}, false, 0, 15000, 2},
		{"cap", price.DiscountSpec{Rate: .2}, price.DiscountSpec{Rate: .1}, price.DiscountSpec{}, false, 25000, 25000, 2},
		{"none", price.DiscountSpec{Rate: .2}, price.DiscountSpec{}, price.DiscountSpec{}, true, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c.Set("coupon", &tc.coupon)
			c.Set("member", &tc.member)
			c.Set("promotion", &tc.promo)
			c.Set("membership", "guest")
			if tc.member != (price.DiscountSpec{}) {
				c.Set("membership", "basic")
			}
			c.Set("metadata", map[string]any{"discounted": tc.blocked})
			c.Set("cap", tc.cap)
			if err := PriceOrder(c, nil); err != nil {
				t.Fatal(err)
			}
			discount, _ := c.Get("discount")
			final, _ := c.Get("final")
			raw, _ := c.Get("applied")
			applied := raw.([]*price.DiscountSpec)
			if discount != tc.want || final != 100000.-tc.want || len(applied) != tc.count {
				t.Fatal(discount, final, applied)
			}
			if tc.name == "defeated" && applied[0] != &tc.member {
				t.Fatal("rejected coupon applied")
			}
		})
	}
}

type scores map[string]float64

func (s scores) Predict(_ string, key string) float64 { return s[key] }
func TestWorkflows(t *testing.T) {
	for _, tc := range []struct {
		name   string
		do     func(tm.Context, tm.Backing) error
		in     map[string]any
		status int
		key    string
		want   any
	}{
		{"manager", ApproveExpense, map[string]any{"role": "manager", "amount": 100, "budget": &approve.Budget{Remaining: 200}}, 0, "approved", true},
		{"denied", ApproveExpense, map[string]any{"role": "employee"}, 403, "", nil},
		{"frozen", ApproveExpense, map[string]any{"role": "manager", "amount": 100, "budget": &approve.Budget{Remaining: 200, Frozen: true}}, 409, "", nil},
		{"legacy", ShowFeature, map[string]any{"beta": true, "legacy": true}, 0, "enabled", false},
		{"beta", ShowFeature, map[string]any{"beta": true, "legacy": false}, 0, "enabled", true},
		{"transition", AcceptRequest, map[string]any{"userID": 1, "ownerID": 1, "state": "pending"}, 0, "state", "accepted"},
		{"wrong state", AcceptRequest, map[string]any{"userID": 1, "ownerID": 1, "state": "accepted"}, 409, "", nil},
		{"nonowner", AcceptRequest, map[string]any{"userID": 2, "ownerID": 1, "state": "pending"}, 403, "", nil},
		{"anonymous", AccessAdmin, map[string]any{}, 401, "", nil},
		{"user", AccessAdmin, map[string]any{"user": 1, "role": "user"}, 403, "", nil},
		{"admin", AccessAdmin, map[string]any{"user": 1, "role": "admin"}, 0, "allowed", true},
		{"allow", ReviewPost, map[string]any{"posts": 1, "body": "post", "classifier": scores{"spam": .7}}, 0, "action", "allow"},
		{"flag", ReviewPost, map[string]any{"posts": 1, "body": "post", "classifier": scores{"spam": .71}}, 0, "action", "flag"},
		{"block", ReviewPost, map[string]any{"posts": 1, "body": "post", "classifier": scores{"nsfw": .81}}, 403, "", nil},
		{"hate", ReviewPost, map[string]any{"posts": 1, "body": "post", "classifier": scores{"hate_speech": .81}}, 403, "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := tm.NewContext()
			for k, v := range tc.in {
				c.Set(k, v)
			}
			err := tc.do(c, nil)
			if tc.status != 0 {
				e, ok := err.(*service.ServiceError)
				if !ok || e.Status != tc.status {
					t.Fatalf("want %d, got %v", tc.status, err)
				}
				if tc.name == "denied" {
					j, _ := c.Get("judgments")
					if _, ok := j.(map[string]any)["집행가능"]; ok {
						t.Fatal("continued after rejection")
					}
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			res, ok := response.From(c)
			if !ok || res.Body[tc.key] != tc.want {
				t.Fatal(res)
			}
		})
	}
}
