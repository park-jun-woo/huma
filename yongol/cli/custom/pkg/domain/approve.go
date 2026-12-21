//ff:func feature=gate type=helper control=sequence
//ff:what Record that the case admitted the live submission.
package domain

import "github.com/tangine/tangine/go/pkg/tangine"

func Approve(ctx tangine.Context, b tangine.Backing) error {
	p, err := current(ctx, b)
	if err != nil {
		return err
	}
	p.approved = true
	return nil
}
