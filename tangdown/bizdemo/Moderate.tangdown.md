# 게시물 검토

기존 게시물이 있는 작성자를 대상으로 한다. 스팸만 감지되면 검토하고 혐오·성인 콘텐츠는 차단한다. `classifier`는 `moderate.Classifier`다. 분류 점수의 문턱과 최종 판정의 확신도를 구분한다.

## tangdown:주제
- 이 문서는 `bizdemo` 의 `Moderate` 이다

## tangdown:참조
- `moderate` 는 `tangstd/moderate` 에서 참조한다
- `response` 는 `tangstd/response` 에서 참조한다
- `errors` 는 `tangstd/errors` 에서 참조한다

## tangdown:규칙
- `작성경험` 는 {post-count: 맥락["posts"], min-posts: 1} 을 기준으로 하는 `moderate`.`HasMinPosts` 쓰는 규칙이다
- `스팸` 는 {body: 맥락["body"], classifier: 맥락["classifier"], category: "spam", threshold: 0.7} 을 기준으로 하는 `moderate`.`ClassificationExceeds` 쓰는 규칙이다
- `혐오` 는 {body: 맥락["body"], classifier: 맥락["classifier"], category: "hate_speech", threshold: 0.8} 을 기준으로 하는 `moderate`.`ClassificationExceeds` 쓰는 규칙이다
- `성인` 는 {body: 맥락["body"], classifier: 맥락["classifier"], category: "nsfw", threshold: 0.8} 을 기준으로 하는 `moderate`.`ClassificationExceeds` 쓰는 규칙이다

## tangdown:사안
- `게시가능` 의 경우에
  1. `작성경험` 은 일반 규칙이다
  2. `스팸` 은 반박 규칙이다
  3. `혐오` 는 예외 규칙이다
  4. `성인` 은 예외 규칙이다
  5. `스팸` 이면 `작성경험` 을 0.75의 세기로 공격한다
  6. `혐오` 이면 `작성경험` 무효다
  7. `성인` 이면 `작성경험` 무효다

## tangdown:업무
- `ReviewPost` 를 한다면
  1. `classifier` 는 필수다
  2. `body` 는 필수다
  3. `posts` 는 필수다
  4. `게시가능` 이 아니면 {code: 403, message: "blocked"} 로 `errors`.`Response` 한다
  5. `게시가능` 확신 65% 이하면 {action: "flag"} 로 `response`.`JSON` 한다
  6. `게시가능` 확신 65% 초과면 {action: "allow"} 로 `response`.`JSON` 한다
