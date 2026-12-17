# approve

[Executable TANGO workflow](../../tango/bizdemo/Approve.tango.md)

Check the manager role before the budget. For a CEO check use `HasApprovalRole` with `role` set to `ceo`.

## Registered functions

`HasApprovalRole`, `IsAboveLevel`, `IsBudgetFrozen`, `IsDirectManager`, `IsSmallAmount`, `IsUnderBudget`, `IsUrgent`

See [Funcs](funcs.go) for the input and output bindings. With the TANGO CLI and sibling modules in `go.work`, run `go test -v -count=1 -run TestExamples .` from `tangobiz/go` to check, generate and execute all six workflows.
