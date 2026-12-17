# policy

[Executable TANGO workflow](../../tango/bizdemo/Policy.tango.md)

Supply authenticated identity and roles from the host. Map the result to HTTP in the caller.

## Registered functions

`HasHeader`, `IsAuthenticated`, `IsIPInList`, `IsInRole`, `IsOwner`, `IsRateLimited`

See [Funcs](funcs.go) for the input and output bindings. With the TANGO CLI and sibling modules in `go.work`, run `go test -v -count=1 -run TestExamples .` from `tangobiz/go` to check, generate and execute all six workflows.
