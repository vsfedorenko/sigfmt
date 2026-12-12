package features

// --- Struct and interface types written inline ---

// An interface type in a var declaration is checked like a named one.
var inlineInterface interface {
	Lookup(
		key string,
	) (string, bool) // want "Signature can be formatted more compactly"
}

// A struct type in a composite literal inside a function body.
func InlineStructInBody() {
	handlers := struct {
		OnEvent func(
			name string,
			payload []byte,
		) error // want "Signature can be formatted more compactly"
	}{}
	_ = handlers
}

// A one-line struct type is left alone, even on a line past the limit:
// gofmt keeps a struct on one line only when its single field is short,
// so the field is never what makes the line long.
var oneLineStructWithAVeryLongNameThatPushesTheLinePastTheLimitOnItsOwnWithoutAnyHelp = struct{ Run func(a, b string) error }{}

// A struct inside a signature is rewritten with the signature, never on
// its own, so the two fixes cannot overlap.
func WithInlineStructParam(cfg struct {
	Cb func(
		a int,
	)
}) { // want "Signature can be formatted more compactly"
}
