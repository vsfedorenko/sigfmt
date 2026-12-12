package length60exact

// Struct func-field packing budget (limit 60, tab width 8): indent + the
// one-line signature text, closing ")" included — same contract as
// interface methods. FnFit raw = 52 fits exactly; FnOver raw = 53 splits.
// One field per type: gofmt would pad-align sibling field names into the
// signature text and shift the boundary.
type SFit struct {
	FnFit func(xxxxxxxxxxxxxxxxxxxxx int, second string) // raw = 52 -> fits
}

type SOver struct {
	FnOver func(xxxxxxxxxxxxxxxxxxxxx int, second string) // want "Signature can be formatted more compactly"
}
