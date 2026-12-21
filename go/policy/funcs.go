//ff:type feature=policy type=model
//ff:what Funcs — the policy package's TANGDOWN-callable functions (rules)
package policy

import "github.com/tangine/tangine/go/pkg/tangine"

// Funcs lists the functions TANGDOWN documents may call from this package.
// Criteria inputs header, role and list are also accepted as the typed Backing
// HeaderSpec, RoleSpec and IPListSpec (see each rule's doc). The IDs and roles
// compared by IsOwner and IsInRole are any: a string, json.Number, integer or
// float, equal by value (int64 5 = "5" = json.Number "5").
var Funcs = tangine.Registry{
	"HasHeader": {Fn: HasHeader, Usage: `
in:
  header: string
  headers: map[string]string
`},
	"IsAuthenticated": {Fn: IsAuthenticated, Usage: `
in:
  user: any
`},
	"IsIPInList": {Fn: IsIPInList, Usage: `
in:
  list: "[]string"
  client-ip: string
`},
	"IsInRole": {Fn: IsInRole, Usage: `
in:
  user: any
  user-role: any
  role: any
`},
	"IsOwner": {Fn: IsOwner, Usage: `
in:
  user: any
  user-id: any
  resource-owner: any
`},
	"IsRateLimited": {Fn: IsRateLimited, Usage: `
in:
  rate-limiter: RateLimiter
  client-ip: string
`},
}
