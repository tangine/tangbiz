# approve

[실행 가능한 TANGDOWN 업무](../../../tangdown/bizdemo/Approve.tangdown.md)

예산에 앞서 관리자 역할을 확인합니다. 최고경영자는 `HasApprovalRole`의 `role`에 `ceo`를 지정해 확인합니다.

## 등록 함수

`HasApprovalRole`, `IsAboveLevel`, `IsBudgetFrozen`, `IsDirectManager`, `IsSmallAmount`, `IsUnderBudget`, `IsUrgent`

입출력 연결은 [Funcs](funcs.go)를 참조하세요. TANGDOWN CLI를 설치하고 `go.work`에 형제 모듈을 포함한 뒤 `tangbiz/go`에서 `go test -v -count=1 -run TestExamples .`을 실행하면 여섯 업무를 모두 검사하고 생성해 실행합니다.
