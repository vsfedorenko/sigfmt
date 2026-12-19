package sigfmt_test

import (
	"fmt"

	"github.com/vsfedorenko/sigfmt"
)

// The settings map is what golangci-lint passes from the linter's
// `settings` in .golangci.yml.
func ExampleNew() {
	plugin, err := sigfmt.New(map[string]any{
		"max-line-len": 100,
		"param-groups": [][]string{{"context.Context", "*sql.Tx"}},
	})
	if err != nil {
		panic(err)
	}
	analyzers, err := plugin.BuildAnalyzers()
	if err != nil {
		panic(err)
	}
	fmt.Println(analyzers[0].Name, "needs", plugin.GetLoadMode())
	// Output:
	// sigfmt needs syntax
}
