//ff:func feature=gate type=helper control=sequence
//ff:what Hand the TANGDOWN outcome back to the suspended live measurement.
package domain

import (
	"fmt"

	"github.com/park-jun-woo/tomun/pkg/quest"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func Resolve(ctx tangine.Context, b tangine.Backing) error {
	p, err := current(ctx, b)
	if err != nil {
		return err
	}
	v, err := tangine.Arg[quest.Verdict](ctx, b, "verdict")
	if err != nil {
		return err
	}
	if p.verdict != nil || p.approved != (v.Outcome == quest.OutPass) {
		return fmt.Errorf("huma: duplicate or inconsistent live judgment")
	}
	p.verdict = &v
	return nil
}
