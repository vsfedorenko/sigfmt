// Package signature describes a function signature found in the source:
// where it is, how it reads on one line and what surrounds it on its
// lines. An Extractor builds one from a declaration, a literal, an
// interface method, a func-typed struct field or a named func type.
package signature

import (
	"go/ast"
	"go/token"
)

// Signature contains metadata about a function signature being analyzed.
type Signature struct {
	Start   token.Pos
	End     token.Pos
	DiagPos token.Pos

	// Head is everything before the type params and params:
	// `func (r *T) Name`, `func` (literal), `Method` (interface method)
	// or `A, B func` (struct field).
	Head string

	// OneLineText is the whole signature rendered on one line.
	OneLineText string
	FuncType    *ast.FuncType

	// PrefixText is the source text before Start on the signature's first
	// line: the indentation, plus any code before it, such as `x := ` before
	// a function literal. SuffixText is the code after End on its last line,
	// trailing comment left out: a function body's ` {`, a struct tag, the
	// `)` closing a call. Neither is emitted or modified; they only budget
	// line length, so a collapsed or packed signature keeps its whole line
	// within the limit. The formatters fill both from the source file.
	PrefixText string
	SuffixText string

	// Tagged marks a struct field with a tag. Its tag ends whichever line
	// the signature closes on, so every packed line reserves room for it.
	Tagged bool
}
