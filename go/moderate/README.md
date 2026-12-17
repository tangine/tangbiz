# moderate

[Executable TANGO workflow](../../tango/bizdemo/Moderate.tango.md)

Supply a working `Classifier` with finite scores. `ClassificationExceeds` compares one category strictly above its threshold. A classifier error yields a negative verdict with error evidence, so check availability before relying on a blocking rule.

## Registered functions

`ClassificationExceeds`, `IsVerifiedUser`, `IsTrustedUser`, `IsNewsContext`, `IsEducational`, `IsAdultChannel`, `HasMinPosts`

See [Funcs](funcs.go) for the input and output bindings. With the TANGO CLI and sibling modules in `go.work`, run `go test -v -count=1 -run TestExamples .` from `tangobiz/go` to check, generate and execute all six workflows.
