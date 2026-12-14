package features

import "context"

// Simple struct with a func field that should be collapsed.
type Handler struct {
	Process func(
		ctx context.Context,
	) error // want "Signature can be formatted more compactly"
}

// Struct with multiple func fields.
type MultiHandler struct {
	// Short field - should be collapsed
	OnStart func(
		id string,
	) error // want "Signature can be formatted more compactly"

	// Field already on one line
	OnStop func() error

	// Long field - should remain split
	OnProcessWithVeryLongNameAndManyParameters func(
		parameterOne string,
		parameterTwo string,
		parameterThree string,
		parameterFour string,
	) error // want "Signature can be formatted more compactly"

	// Field with multiple return values - should be collapsed
	GetData func(
		key string,
	) (string, error) // want "Signature can be formatted more compactly"
}

// Struct with func fields with generics.
type GenericHandler[T any] struct {
	Process func(
		item T,
	) error // want "Signature can be formatted more compactly"

	Transform func(item T) T
}

// Struct with regular fields and func fields.
type MixedStruct struct {
	Name string
	Age  int

	Validate func(
		value string,
	) bool // want "Signature can be formatted more compactly"

	Transform func(input string) string
}

// Struct with variadic parameters in func field.
type VariadicHandler struct {
	Process func(
		items ...string,
	) error // want "Signature can be formatted more compactly"
}

// Struct with func field having named return values.
type NamedReturnsHandler struct {
	Process func(
		id string,
	) (result string, err error) // want "Signature can be formatted more compactly"
}

// Struct with func field with mixed parameters.
type MixedParamsHandler struct {
	Process func(
		a, b int,
		c string,
	) error // want "Signature can be formatted more compactly"
}

// Complex case: struct declared inside a function,
// and inside the struct a field with multi-line function.
func ComplexCase() {
	type LocalStruct struct {
		// This field should be collapsed
		Handler func(
			ctx context.Context,
			id string,
		) error // want "Signature can be formatted more compactly"

		// This field is already on one line
		Simple func() error

		// This long field should remain split
		VeryLongHandler func(
			parameterWithVeryLongName string,
			anotherParameterWithVeryLongName string,
			yetAnotherParameterWithVeryLongName string,
		) error // want "Signature can be formatted more compactly"
	}
	_ = LocalStruct{}
}

// Another complex case: nested structs.
func NestedStructCase() {
	type Outer struct {
		Inner struct {
			// Field in a nested anonymous struct - checked too
			Process func(
				data string,
			) error // want "Signature can be formatted more compactly"
		}

		// Field in main struct - should be collapsed
		Transform func(
			input string,
		) string // want "Signature can be formatted more compactly"
	}

	_ = Outer{}
}

// Anonymous struct in variable with func field - checked too.
var anonymousStruct = struct {
	Handler func(
		id string,
	) error // want "Signature can be formatted more compactly"

	Simple func() error
}{
	Handler: func(id string) error { return nil },
	Simple:  func() error { return nil },
}

// Struct with func field returning a function.
type HigherOrderHandler struct {
	GetHandler func(
		config string,
	) func(string) error // want "Signature can be formatted more compactly"
}

// Struct with func field taking a function as parameter.
type CallbackHandler struct {
	Process func(
		callback func(string) error,
	) error // want "Signature can be formatted more compactly"

	ProcessMultiple func(callback func(string) error, fallback func() error) error
}

// Multi-name func fields: several names share one func type. The fix must
// keep every name — dropping any silently deletes a struct field.
type MultiNameHandler struct {
	OnEvent, OnSignal func(
		id string,
	) error // want "Signature can be formatted more compactly"

	OnTick func() error
}

// Multi-name field too long for one line — packing path must preserve names.
type MultiNamePacked struct {
	Primary, Secondary func(
		requestIdentifier string,
		userIdentifier string,
		traceIdentifier string,
		spanIdentifier string,
		extraIdentifier string,
		moreIdentifier string,
	) error // want "Signature can be formatted more compactly"
}

// gofmt aligns the field types, so the padding after check counts toward the
// line: it is past the limit even though "check func(...)" alone fits.
type AlignedFields struct {
	ReadTimeoutForTheWholeRequestInSeconds int
	check                                  func(firstArgument string, secondArgument int, thirdArgument bool, fourth []byte) error // want "Signature can be formatted more compactly"
}
