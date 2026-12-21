//ff:func feature=gate type=helper control=sequence
//ff:what Hold server resources around the complete TANGO iteration.
package domain

import (
	"context"
	"os"

	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/humaquest"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func LiveGates(ctx toulmin.Context, b toulmin.Backing) error {
	session, err := toulmin.Arg[string](ctx, b, "session")
	if err != nil {
		return err
	}
	out, err := toulmin.Arg[string](ctx, b, "out")
	if err != nil {
		return err
	}
	model, err := toulmin.Arg[string](ctx, b, "model")
	if err != nil {
		return err
	}
	limit, err := toulmin.Arg[int64](ctx, b, "limit")
	if err != nil {
		return err
	}
	measureOnly, err := toulmin.Arg[bool](ctx, b, "measure-only")
	if err != nil {
		return err
	}
	gates := func(c context.Context, yield func(any) error) error {
		def := humaquest.LiveDefinition{Definition: humaquest.Def(), Judge: liveJudge(c, yield)}
		return humaquest.LiveCover(def, session, out, model, int(limit), measureOnly, os.Stdout)
	}
	return b.Set(ctx, "gates", gates)
}
