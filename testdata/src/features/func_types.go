package features

import "io"

// Named func types are formatted like function signatures. The name and any
// type params before `func` stay as written.

type Importer func(imports map[string]string, path, sourceDirectory string, lookup func(string) (io.ReadCloser, error)) (string, error) // want "Signature can be formatted more compactly"

type (
	ShortCallback                            func(value int) error
	MapperWithContext[Input any, Output any] func(input Input, index int, previous Output, accumulated []Output, done bool) (Output, error) // want "Signature can be formatted more compactly"
)

type CollapsedFuncType func(
	value int, name string,
	enabled bool) error // want "Signature can be formatted more compactly"

// A vertical layout that does not fit one line is kept, as for functions.
type VerticalFuncType func(
	firstValueWithALongName int,
	secondValueWithALongName string,
	thirdValueWithALongName []byte,
	fourthValueWithALongName map[string]bool,
) error
