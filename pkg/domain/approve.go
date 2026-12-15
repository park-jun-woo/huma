//ff:func feature=gate type=helper control=sequence
//ff:what Record that the case admitted the live submission.
package domain

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

func Approve(ctx toulmin.Context, b toulmin.Backing) error {
	p, err := current(ctx, b)
	if err != nil {
		return err
	}
	p.approved = true
	return nil
}
