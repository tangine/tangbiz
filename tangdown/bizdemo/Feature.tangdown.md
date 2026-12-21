# 베타 기능 공개

베타 참여자에게 공개하되 구형 브라우저는 제외한다. 호스트가 판별한 두 불리언을 받는다.

## tangdown:주제
- 이 문서는 `bizdemo` 의 `Feature` 이다

## tangdown:참조
- `feature` 는 `tangstd/feature` 에서 참조한다
- `response` 는 `tangstd/response` 에서 참조한다

## tangdown:규칙
- `참여자` 는 {beta: 맥락["beta"]} 을 기준으로 하는 `feature`.`IsBetaUser` 쓰는 규칙이다
- `구형` 는 {legacy-browser: 맥락["legacy"]} 을 기준으로 하는 `feature`.`IsLegacyBrowser` 쓰는 규칙이다

## tangdown:사안
- `공개가능` 의 경우에
  1. `참여자` 는 일반 규칙이다
  2. `구형` 은 예외 규칙이다
  3. `구형` 이면 `참여자` 무효다

## tangdown:업무
- `ShowFeature` 를 한다면
  1. `beta` 는 필수다
  2. `legacy` 는 필수다
  3. `공개가능` 이면 {enabled: true} 로 `response`.`JSON` 한다
  4. `공개가능` 이 아니면 {enabled: false} 로 `response`.`JSON` 한다
