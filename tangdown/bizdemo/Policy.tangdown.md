# 관리자 전용 접근

서버가 인증한 사용자와 역할을 입력으로 받는다. 인증되지 않은 요청과 인증된 일반 사용자를 구분한다.

## tangdown:주제
- 이 문서는 `bizdemo` 의 `Policy` 이다

## tangdown:참조
- `policy` 는 `tangstd/policy` 에서 참조한다
- `response` 는 `tangstd/response` 에서 참조한다
- `errors` 는 `tangstd/errors` 에서 참조한다

## tangdown:규칙
- `로그인` 는 {user: 맥락["user"]} 을 기준으로 하는 `policy`.`IsAuthenticated` 쓰는 규칙이다
- `관리자` 는 {user: 맥락["user"], user-role: 맥락["role"], role: "admin"} 을 기준으로 하는 `policy`.`IsInRole` 쓰는 규칙이다

## tangdown:사안
- `인증성공` 의 경우에
  1. `로그인` 은 일반 규칙이다
- `관리권한` 의 경우에
  1. `관리자` 는 일반 규칙이다

## tangdown:업무
- `AccessAdmin` 을 한다면
  1. `인증성공` 이 아니면 {code: 401, message: "login_required"} 로 `errors`.`Response` 한다
  2. `관리권한` 이 아니면 {code: 403, message: "admin_required"} 로 `errors`.`Response` 한다
  3. {allowed: true} 로 `response`.`JSON` 한다
