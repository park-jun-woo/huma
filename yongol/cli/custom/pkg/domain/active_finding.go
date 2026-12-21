//ff:func feature=gate type=helper control=iteration dimension=1
//ff:what Extract the unique counter selected by supersession.
package domain

import (
	"fmt"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func activeFinding(row toulmin.EvalResult) (string, error) {
	var id string
	for _, entry := range row.Trace {
		if entry.Role != "counter" || !entry.Activated {
			continue
		}
		if err, ok := entry.Evidence.(error); ok {
			return "", err
		}
		if entry.Excluded {
			continue
		}
		key, ok := entry.Evidence.(string)
		if !ok || key == "" || id != "" {
			return "", fmt.Errorf("huma: ambiguous or missing counter evidence for %s", entry.Name)
		}
		id = key
	}
	return id, nil
}
