# state

[Executable TANGO workflow](../../tango/bizdemo/State.tango.md)

The example returns the next state. The caller must check the current state again when persisting a transition. Dynamic registration and diagram generation are outside this example.

## Registered functions

`IsCurrentState`, `IsExpired`, `IsOwner`

See [Funcs](funcs.go) for the input and output bindings. With the TANGO CLI and sibling modules in `go.work`, run `go test -v -count=1 -run TestExamples .` from `tangobiz/go` to check, generate and execute all six workflows.
