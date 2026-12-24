# price

[실행 가능한 TANGDOWN 업무](../../../tangdown/bizdemo/Price.tangdown.md)

각 할인을 따로 평가해 거부한 할인에는 null을 전달합니다. 적용액을 합산하되 주문 금액이나 양수로 설정한 한도를 넘지 않도록 합니다. 예제 호출 전 쿠폰을 코드로 걸러 냅니다.

## 등록 함수

`CalculateDiscount`, `SumDiscounts`, `CapDiscount`, `HasCoupon`, `IsMemberLevel`, `HasActivePromotion`, `IsAlreadyDiscounted`, `IsBulkOrder`

입출력 연결은 [Funcs](funcs.go)를 참조하세요. TANGDOWN CLI를 설치하고 `go.work`에 형제 모듈을 포함한 뒤 `tangbiz/go`에서 `go test -v -count=1 -run TestExamples .`을 실행하면 여섯 업무를 모두 검사하고 생성해 실행합니다.
