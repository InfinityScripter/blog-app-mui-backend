// Package utils has pure functions without HTTP and the database.
package utils

// Value returns what the pointer holds, or the zero value.
func Value[T any](pointer *T) T {
	if pointer == nil {
		var zero T

		return zero
	}

	return *pointer
}

// Int converts a number that the spec already checked to be whole. Clients may write it as 5.0 or 1e6.
func Int(number *float64) *int {
	if number == nil {
		return nil
	}

	return new(int(*number))
}
