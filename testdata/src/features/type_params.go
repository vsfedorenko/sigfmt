package features

// --- Long type parameter lists ---

type typeParamNumber interface{ ~int | ~int64 | ~float64 }

// The type params alone run past the limit: they are wrapped, and the
// params follow the closing bracket.
func WrapTypeParams[LookupKeyTypeParameter comparable, StoredValueTypeParameter any, AccumulatorTypeParameter typeParamNumber](keys []LookupKeyTypeParameter, acc AccumulatorTypeParameter) StoredValueTypeParameter { // want "Signature can be formatted more compactly"
	var v StoredValueTypeParameter
	return v
}

// Wrapped type params pack several to a line.
func WrapManyTypeParams[FirstKeyTypeParameter comparable, SecondKeyTypeParameter comparable, FirstValueTypeParameter any, SecondValueTypeParameter any, AccumulatorTypeParameter typeParamNumber](a FirstKeyTypeParameter, b SecondKeyTypeParameter) { // want "Signature can be formatted more compactly"
}

// With no params, `()` and the results must share the line of the type
// params' closing bracket.
func WrapTypeParamsNoParams[KeyTypeParameter comparable, ValueTypeParameter any, AccumulatorTypeParameter typeParamNumber]() int { // want "Signature can be formatted more compactly"
	return 0
}

// Params written one per line do not keep the type params from being
// wrapped; the params are packed after them.
func WrapTypeParamsOnePerLine[KeyTypeParameter comparable, ValueTypeParameter any, AccumulatorTypeParameter typeParamNumber](
	first KeyTypeParameter,
	second ValueTypeParameter,
) { // want "Signature can be formatted more compactly"
}

// Type params that are already wrapped and params one per line are left
// alone.
func AlreadyWrappedTypeParams[
	KeyTypeParameter comparable, ValueTypeParameter any, AccumulatorTypeParameter typeParamNumber,
](
	first KeyTypeParameter,
	second ValueTypeParameter,
) {
}

// Type params that fit on the line stay there; only the params are packed.
func ShortTypeParamsLongParams[K comparable, V any](firstParameterName map[K]V, secondParameterName []K, thirdParameterName V) { // want "Signature can be formatted more compactly"
}
