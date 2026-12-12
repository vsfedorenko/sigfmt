package length60exact

// Interface method packing budget (limit 60, tab width 8): indent + the
// one-line signature text, closing ")" and results included. DoFit
// raw = 52 fits exactly (8 + 52 = 60, inclusive); DoOver raw = 53 is one
// column over and splits — aggressive packing never leaves an over-limit
// one-liner in place.
type IFit interface {
	DoFit(xxxxxxxxxxxxxxxxxxxxxxxxxx int, second string)  // raw = 52 -> fits
	DoOver(xxxxxxxxxxxxxxxxxxxxxxxxxx int, second string) // want "Signature can be formatted more compactly"
}
