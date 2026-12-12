package domain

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

	// SuffixText is the source text that follows End on the signature's last
	// line but is NOT part of the rewritten range — today, a struct tag
	// (` `json:"..."``). It is never emitted or modified; its only role is
	// length budgeting, so a collapsed or packed line keeps the whole
	// construct (signature + suffix) within the line limit.
	SuffixText string
}
