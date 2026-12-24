# feature

[실행 가능한 TANGDOWN 업무](../../../tangdown/bizdemo/Feature.tangdown.md)

베타 회원 여부와 구형 브라우저 감지 결과를 근거로 전달합니다. 예제는 정적 플래그를 선언합니다.

## 등록 함수

`IsBetaUser`, `IsInternalStaff`, `IsRegion`, `HasAttribute`, `IsLegacyBrowser`, `IsUserInPercentage`

입출력 연결은 [Funcs](funcs.go)를 참조하세요. TANGDOWN CLI를 설치하고 `go.work`에 형제 모듈을 포함한 뒤 `tangbiz/go`에서 `go test -v -count=1 -run TestExamples .`을 실행하면 여섯 업무를 모두 검사하고 생성해 실행합니다.
