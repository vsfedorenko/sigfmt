package length60exact

// FuncFit: line length with " {" = 60 -> must collapse (inclusive limit).
func FuncFit(
	xxxxxxxxxxxxxxxxxxxxxxxxx int,
	second string,
) { // want "Signature can be formatted more compactly"
	_ = second
}

// FuncOver: line length with " {" = 61 -> must stay multi-line.
func FuncOver(
	xxxxxxxxxxxxxxxxxxxxxxxxx int,
	second string,
) {
	_ = second
}
