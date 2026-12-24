# policy

[실행 가능한 TANGDOWN 업무](../../../tangdown/bizdemo/Policy.tangdown.md)

호스트가 인증한 신원과 역할을 전달합니다. 호출자가 결과를 HTTP 응답으로 변환합니다.

## 등록 함수

`HasHeader`, `IsAuthenticated`, `IsIPInList`, `IsInRole`, `IsOwner`, `IsRateLimited`

입출력 연결은 [Funcs](funcs.go)를 참조하세요. TANGDOWN CLI를 설치하고 `go.work`에 형제 모듈을 포함한 뒤 `tangbiz/go`에서 `go test -v -count=1 -run TestExamples .`을 실행하면 여섯 업무를 모두 검사하고 생성해 실행합니다.
