package length60exact

type R struct{}

// MethFit: line length incl receiver and " {" = 60 -> must collapse (inclusive limit).
func (r *R) MethFit(
	xxxxxxxxxxxxxxxxxx int,
	second string,
) { // want "Signature can be formatted more compactly"
	_ = r
}

// MethOver: line length incl receiver and " {" = 61 -> must stay multi-line.
func (r *R) MethOver(
	xxxxxxxxxxxxxxxxxx int,
	second string,
) {
	_ = r
}
