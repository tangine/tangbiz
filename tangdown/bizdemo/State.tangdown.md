# 신청 수락

신청 소유자만 대기 상태를 수락 상태로 전이할 수 있다. 예제는 다음 상태를 반환한다. 영속화하는 서비스에서는 저장 시 현재 상태도 함께 확인한다.

## tangdown:주제
- 이 문서는 `bizdemo` 의 `State` 이다

## tangdown:참조
- `state` 는 `tangstd/state` 에서 참조한다
- `response` 는 `tangstd/response` 에서 참조한다
- `errors` 는 `tangstd/errors` 에서 참조한다

## tangdown:규칙
- `소유자` 는 {user-id: 맥락["userID"], resource-owner-id: 맥락["ownerID"]} 을 기준으로 하는 `state`.`IsOwner` 쓰는 규칙이다
- `대기중` 는 {from: "pending", current-state: 맥락["state"]} 을 기준으로 하는 `state`.`IsCurrentState` 쓰는 규칙이다

## tangdown:사안
- `수락권한` 의 경우에
  1. `소유자` 는 일반 규칙이다
- `수락가능` 의 경우에
  1. `대기중` 은 일반 규칙이다

## tangdown:업무
- `AcceptRequest` 를 한다면
  1. `수락권한` 이 아니면 {code: 403, message: "owner_required"} 로 `errors`.`Response` 한다
  2. `수락가능` 이 아니면 {code: 409, message: "not_pending"} 로 `errors`.`Response` 한다
  3. {state: "accepted"} 로 `response`.`JSON` 한다
