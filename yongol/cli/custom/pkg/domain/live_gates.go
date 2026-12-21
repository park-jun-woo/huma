//ff:func feature=gate type=helper control=sequence
//ff:what Hold server resources around the complete TANGDOWN iteration.
package domain

import (
	"context"
	"os"

	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/humaquest"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func LiveGates(ctx tangine.Context, b tangine.Backing) error {
	session, err := tangine.Arg[string](ctx, b, "session")
	if err != nil {
		return err
	}
	out, err := tangine.Arg[string](ctx, b, "out")
	if err != nil {
		return err
	}
	model, err := tangine.Arg[string](ctx, b, "model")
	if err != nil {
		return err
	}
	limit, err := tangine.Arg[int64](ctx, b, "limit")
	if err != nil {
		return err
	}
	measureOnly, err := tangine.Arg[bool](ctx, b, "measure-only")
	if err != nil {
		return err
	}
	gates := func(c context.Context, yield func(any) error) error {
		def := humaquest.LiveDefinition{Definition: humaquest.Def(), Judge: liveJudge(c, yield)}
		return humaquest.LiveCover(def, session, out, model, int(limit), measureOnly, os.Stdout)
	}
	return b.Set(ctx, "gates", gates)
}
