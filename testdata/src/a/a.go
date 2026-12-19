// Package a is analyzed with the default settings.
package a

import "context"

// Collapse fits one line.
func Collapse(
	ctx context.Context,
	id string,
) error { // want "Signature can be formatted more compactly"
	return nil
}

// Fits is left alone.
func Fits(ctx context.Context, id string) error {
	return nil
}

// Store is packed: its methods do not fit one line.
type Store interface {
	Find(
		ctx context.Context,
		firstIdentifier string,
		secondIdentifier string,
		thirdIdentifier string,
		fourthIdentifier string,
		limit int,
		offset int,
	) ([]string, error) // want "Signature can be formatted more compactly"
}

// Hooks are aligned by gofmt once they sit on one line each: the fix of
// the first carries the padding.
type Hooks struct {
	OnOpen func(
		id string,
	) error // want "Signature can be formatted more compactly"
	OnShutdown func(
		id string,
	) error // want "Signature can be formatted more compactly"
}

var _ = func(
	id string,
) { // want "Signature can be formatted more compactly"
}
