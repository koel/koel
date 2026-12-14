package support

// ValueOf is the zero value for nil.
func ValueOf[T any](pointer *T) T {
	if pointer == nil {
		return *new(T)
	}

	return *pointer
}

// NilIfZero points to the value, or is nil for the zero value.
func NilIfZero[T comparable](value T) *T {
	if value == *new(T) {
		return nil
	}

	return &value
}
