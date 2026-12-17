//ff:type feature=price type=model
//ff:what Funcs — price 패키지의 TANGO 호출 함수 (할인 rule)
package price

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// Funcs lists the functions TANGO documents may call from this package.
// discount is also taken from a typed *DiscountSpec, level and discount from
// a typed *MemberSpec, min-quantity from a typed *BulkOrderSpec, when one is
// attached.
var Funcs = toulmin.Registry{
	"CalculateDiscount": {Fn: CalculateDiscount, Usage: `
in:
  base-price: float64
  discount: "*DiscountSpec"
out:
  item: map[string]any
`},
	"SumDiscounts": {Fn: SumDiscounts, Usage: `
in:
  items: "[]any"
out:
  total: float64
  applied: "[]*DiscountSpec"
`},
	"CapDiscount": {Fn: CapDiscount, Usage: `
in:
  base-price: float64
  total: float64
  cap: float64
out:
  discount: float64
  final: float64
`},
	"HasCoupon": {Fn: HasCoupon, Usage: `
in:
  base-price: float64
  coupons: "[]Coupon"
  discount: "*DiscountSpec"
`},
	"IsMemberLevel": {Fn: IsMemberLevel, Usage: `
in:
  membership: string
  level: string
  discount: "*DiscountSpec"
`},
	"HasActivePromotion": {Fn: HasActivePromotion, Usage: `
in:
  promotions: "[]Promotion"
  discount: "*DiscountSpec"
`},
	"IsAlreadyDiscounted": {Fn: IsAlreadyDiscounted, Usage: `
in:
  request-metadata: map[string]any
`},
	"IsBulkOrder": {Fn: IsBulkOrder, Usage: `
in:
  quantity: int64
  min-quantity: int64
`},
}
