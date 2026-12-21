//ff:type feature=gate type=model
//ff:what Bindings for the reins submission case and instrumented loop.
package domain

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

var Funcs = toulmin.Registry{
	"Bind": {Fn: Bind, Usage: `
out:
  def: any
  opts: any
`},
	"Violated": {Fn: Violated, Usage: `
in:
  id: string
  gate: any
`},
	"Verdict": {Fn: Verdict, Usage: `
in:
  gate: any
  result: any
out:
  verdict: any
`},

	"Approve": {Fn: Approve, Usage: `
in:
  gate: any
`},
	"Resolve": {Fn: Resolve, Usage: `
in:
  gate: any
  verdict: any
`},
	"LiveGates": {Fn: LiveGates, Usage: `
in:
  session: string
  out: string
  model: string
  limit: int64
  measure-only: bool
out:
  gates: any
`},
}
