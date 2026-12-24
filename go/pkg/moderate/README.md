# moderate

[실행 가능한 TANGDOWN 업무](../../../tangdown/bizdemo/Moderate.tangdown.md)

유한한 점수를 반환하는 `Classifier`가 필요합니다. `ClassificationExceeds`는 한 범주의 점수가 임계값을 초과할 때만 성립합니다. 분류기 오류 시 부정 판정과 함께 오류 근거를 반환하므로 차단 규칙에 사용하기 전에 분류기가 작동하는지 확인합니다.

## 등록 함수

`ClassificationExceeds`, `IsVerifiedUser`, `IsTrustedUser`, `IsNewsContext`, `IsEducational`, `IsAdultChannel`, `HasMinPosts`

입출력 연결은 [Funcs](funcs.go)를 참조하세요. TANGDOWN CLI를 설치하고 `go.work`에 형제 모듈을 포함한 뒤 `tangbiz/go`에서 `go test -v -count=1 -run TestExamples .`을 실행하면 여섯 업무를 모두 검사하고 생성해 실행합니다.
