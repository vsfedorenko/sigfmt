package render

import (
	"go/ast"
	"strings"
)

// Names joins identifiers the way a field declares them: "a, b, c".
func Names(names []*ast.Ident) string {
	var sb strings.Builder
	for i, name := range names {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(name.Name)
	}
	return sb.String()
}
