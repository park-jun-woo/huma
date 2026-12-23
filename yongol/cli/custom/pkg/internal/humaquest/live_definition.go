//ff:type feature=gate type=model
//ff:what Route a live submission to the enclosing TANGDOWN iterator.
package humaquest

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
)

type LiveDefinition struct {
	gate.Definition
	Judge func(gate.Context) (quest.Verdict, error)
}
