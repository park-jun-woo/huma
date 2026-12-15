//ff:func feature=gate type=helper control=sequence
//ff:what Deliver a live measurement to the consumer before committing the verdict.
package humaquest

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
)

func judgeCover(def gate.Definition, ctx gate.Context) (quest.Verdict, error) {
	if live, ok := def.(LiveDefinition); ok {
		return live.Judge(ctx)
	}
	return evaluate(def, ctx), nil
}
