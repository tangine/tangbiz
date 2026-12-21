# 지출 결재

팀장 권한부터 확인한다. 잔액이 충분해도 동결된 예산은 집행할 수 없다. `budget`은 `*approve.Budget`이다.

## tangdown:주제
- 이 문서는 `bizdemo` 의 `Approve` 이다

## tangdown:참조
- `approve` 는 `tangstd/approve` 에서 참조한다
- `response` 는 `tangstd/response` 에서 참조한다
- `errors` 는 `tangstd/errors` 에서 참조한다

## tangdown:규칙
- `팀장` 는 {approver-role: 맥락["role"], role: "manager"} 을 기준으로 하는 `approve`.`HasApprovalRole` 쓰는 규칙이다
- `잔액충분` 는 {budget: 맥락["budget"], amount: 맥락["amount"]} 을 기준으로 하는 `approve`.`IsUnderBudget` 쓰는 규칙이다
- `동결` 는 {budget: 맥락["budget"]} 을 기준으로 하는 `approve`.`IsBudgetFrozen` 쓰는 규칙이다

## tangdown:사안
- `결재권한` 의 경우에
  1. `팀장` 은 일반 규칙이다
- `집행가능` 의 경우에
  1. `잔액충분` 은 일반 규칙이다
  2. `동결` 은 예외 규칙이다
  3. `동결` 이면 `잔액충분` 무효다

## tangdown:업무
- `ApproveExpense` 를 한다면
  1. `결재권한` 이 아니면 {code: 403, message: "approval_denied"} 로 `errors`.`Response` 한다
  2. `집행가능` 이 아니면 {code: 409, message: "budget_unavailable"} 로 `errors`.`Response` 한다
  3. {approved: true} 로 `response`.`JSON` 한다
