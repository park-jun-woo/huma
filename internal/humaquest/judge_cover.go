//ff:func feature=gate type=helper control=sequence
//ff:what Deliver a live measurement to the consumer before committing the verdict.
package humaquest

import (
	"fmt"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
)

func judgeCover(def gate.Definition, ctx gate.Context) (quest.Verdict, error) {
	judge, ok := def.(interface {
		judge(gate.Context) (quest.Verdict, error)
	})
	if !ok {
		return quest.Verdict{}, fmt.Errorf("live coverage requires a submission case")
	}
	return judge.judge(ctx)
}

func (live LiveDefinition) judge(ctx gate.Context) (quest.Verdict, error) {
	if live.Judge == nil {
		return quest.Verdict{}, fmt.Errorf("live coverage requires a submission case")
	}
	return live.Judge(ctx)
}
