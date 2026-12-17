# feature

[Executable TANGO workflow](../../tango/bizdemo/Feature.tango.md)

Supply beta membership and legacy browser detection as facts. The example declares a static flag.

## Registered functions

`IsBetaUser`, `IsInternalStaff`, `IsRegion`, `HasAttribute`, `IsLegacyBrowser`, `IsUserInPercentage`

See [Funcs](funcs.go) for the input and output bindings. With the TANGO CLI and sibling modules in `go.work`, run `go test -v -count=1 -run TestExamples .` from `tangobiz/go` to check, generate and execute all six workflows.
