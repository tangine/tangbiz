# 중복 가능한 할인 정산

주문마다 새 맥락을 사용한다. 금액 단위는 원이다. `coupons`는 해당 쿠폰에 대해 미리 조회한 목록이다. `HasCoupon`은 목록의 최소 주문액만 확인한다. 할인 기준 세 개는 각각 `*price.DiscountSpec`이다.

## tangdown:주제
- 이 문서는 `bizdemo` 의 `Price` 이다

## tangdown:참조
- `price` 는 `tangstd/price` 에서 참조한다

## tangdown:규칙
- `쿠폰보유` 는 {coupons: 맥락["coupons"], base-price: 맥락["base"], discount: 맥락["coupon"]} 을 기준으로 하는 `price`.`HasCoupon` 쓰는 규칙이다
- `기할인` 은 {request-metadata: 맥락["metadata"]} 을 기준으로 하는 `price`.`IsAlreadyDiscounted` 쓰는 규칙이다
- `기본회원` 은 {membership: 맥락["membership"], level: "basic", discount: 맥락["member"]} 을 기준으로 하는 `price`.`IsMemberLevel` 쓰는 규칙이다
- `행사진행` 은 {promotions: 맥락["promotions"], discount: 맥락["promotion"]} 을 기준으로 하는 `price`.`HasActivePromotion` 쓰는 규칙이다

## tangdown:사안
- `쿠폰가능` 의 경우에
  1. `쿠폰보유` 는 일반 규칙이다
  2. `기할인` 은 예외 규칙이다
  3. `기할인` 이면 `쿠폰보유` 무효다
- `회원가능` 의 경우에
  1. `기본회원` 은 일반 규칙이다
- `행사가능` 의 경우에
  1. `행사진행` 은 일반 규칙이다

## tangdown:업무
- `PriceOrder` 를 한다면
  1. `base` 는 필수다
  2. `metadata` 는 필수다
  3. `cap` 는 필수다
  4. `coupons` 는 필수다
  5. `membership` 는 필수다
  6. `promotions` 는 필수다
  7. `coupon` 는 필수다
  8. `member` 는 필수다
  9. `promotion` 는 필수다
  10. `쿠폰가능` 이면 {base-price: 맥락["base"], discount: 맥락["coupon"]} 로 `price`.`CalculateDiscount` 해서 {item: 맥락["couponItem"]} 에 쓴다
  11. `쿠폰가능` 이 아니면 {base-price: 맥락["base"], discount: null} 로 `price`.`CalculateDiscount` 해서 {item: 맥락["couponItem"]} 에 쓴다
  12. `회원가능` 이면 {base-price: 맥락["base"], discount: 맥락["member"]} 로 `price`.`CalculateDiscount` 해서 {item: 맥락["memberItem"]} 에 쓴다
  13. `회원가능` 이 아니면 {base-price: 맥락["base"], discount: null} 로 `price`.`CalculateDiscount` 해서 {item: 맥락["memberItem"]} 에 쓴다
  14. `행사가능` 이면 {base-price: 맥락["base"], discount: 맥락["promotion"]} 로 `price`.`CalculateDiscount` 해서 {item: 맥락["promotionItem"]} 에 쓴다
  15. `행사가능` 이 아니면 {base-price: 맥락["base"], discount: null} 로 `price`.`CalculateDiscount` 해서 {item: 맥락["promotionItem"]} 에 쓴다
  16. {items: [맥락["couponItem"], 맥락["memberItem"], 맥락["promotionItem"]]} 로 `price`.`SumDiscounts` 해서 {total: 맥락["total"], applied: 맥락["applied"]} 에 쓴다
  17. {base-price: 맥락["base"], total: 맥락["total"], cap: 맥락["cap"]} 로 `price`.`CapDiscount` 해서 {discount: 맥락["discount"], final: 맥락["final"]} 에 쓴다
