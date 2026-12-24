# state

[실행 가능한 TANGDOWN 업무](../../../tangdown/bizdemo/State.tangdown.md)

예제는 다음 상태를 반환합니다. 전이를 저장할 때는 호출자가 현재 상태를 다시 확인해야 합니다. 동적 등록과 다이어그램 생성은 예제에서 다루지 않습니다.

## 등록 함수

`IsCurrentState`, `IsExpired`, `IsOwner`

입출력 연결은 [Funcs](funcs.go)를 참조하세요. TANGDOWN CLI를 설치하고 `go.work`에 형제 모듈을 포함한 뒤 `tangbiz/go`에서 `go test -v -count=1 -run TestExamples .`을 실행하면 여섯 업무를 모두 검사하고 생성해 실행합니다.
