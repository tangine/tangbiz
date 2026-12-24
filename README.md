# tangbiz

[![version](https://img.shields.io/badge/version-v1.0.2-blue)](https://github.com/tangine/tangbiz/releases)

Go로 작성한 TANGDOWN 앱의 업무 규칙과 계산을 제공합니다. 호스트가 근거를 제공하고 마크다운 업무에서 어느 규칙을 평가하고 언제 계산할지 정합니다.

## 가격 계산 실습

[Price.tangdown.md](tangdown/bizdemo/Price.tangdown.md)는 쿠폰, 회원 할인, 프로모션을 함께 적용합니다. 10만 원 주문에 20% 쿠폰과 회원 할인 10%를 적용하면 총 3만 원이 할인됩니다. 할인 한도가 2만 5천 원이면 결제액은 7만 5천 원입니다. [TestPriceOrder](go/testdata/bizdemo_test.go)의 `cap` 사례를 참조하세요.

주문마다 새 맥락을 만들고 적용 가능한 쿠폰을 전달하세요. 쿠폰 규칙은 최소 구매 금액을 검사합니다. 처리 순서는 예제에, 개별 함수는 [price](go/pkg/price/)에 있습니다.

| 예제 | Go 패키지 |
| --- | --- |
| [결재](tangdown/bizdemo/Approve.tangdown.md) | [approve](go/pkg/approve/) |
| [기능 접근](tangdown/bizdemo/Feature.tangdown.md) | [feature](go/pkg/feature/) |
| [콘텐츠 검토](tangdown/bizdemo/Moderate.tangdown.md) | [moderate](go/pkg/moderate/) |
| [정책](tangdown/bizdemo/Policy.tangdown.md) | [policy](go/pkg/policy/) |
| [상태 전이](tangdown/bizdemo/State.tangdown.md) | [state](go/pkg/state/) |

## Go 테스트

Go 1.27.5와 Git을 준비하고 빈 디렉터리에서 시작합니다. [모듈](go/go.mod)이 로컬 경로로 Tangine을 참조하므로 두 저장소를 나란히 둡니다.

```sh
git clone https://github.com/tangine/tangine.git
git clone https://github.com/tangine/tangbiz.git
cd tangbiz/go
GOWORK=off go test ./...
```

다른 모듈에서 `github.com/tangine/tangbiz/go`를 가져올 때는 두 Go 모듈을 모두 워크스페이스에 포함하세요. 의존 모듈의 로컬 replace 설정은 상위 모듈에 전파되지 않습니다.

## TANGDOWN 예제 검사

[TANGDOWN CLI](https://github.com/tangine/tangdown)를 설치하고 `tangdown`를 PATH에 추가합니다. 앞서 사용한 디렉터리에서 아래 명령으로 저장소들의 상위 폴더에 공유 워크스페이스를 만듭니다. 기존 워크스페이스라면 `go work init` 대신 `go work use`로 빠진 모듈만 추가합니다.

```sh
cd ../..
for lib in tangstd tangweb tangcore; do
  git clone "https://github.com/tangine/$lib.git"
done
go work init ./tangine/go ./tangbiz/go ./tangstd/go ./tangweb/go ./tangcore/go
cd tangbiz/go
GOWORK=auto tangdown check md ../tangdown/bizdemo
go test -count=1 -v -run '^TestExamples$' .
```

통합 시험은 예제를 Go로 생성해 실행합니다. CLI나 Go 워크스페이스가 없으면 건너뛰므로 TestExamples의 PASS 표시를 확인하세요.

## 기여자

[박준우](https://github.com/park-jun-woo)가 설계와 개발을 이끌고 [OpenAI Codex](https://github.com/codex)가 구현과 문서 작성에 참여했습니다.

## 라이선스

[MIT](LICENSE). 의존성 관련 고지는 [NOTICE](NOTICE)를 참조하세요.
