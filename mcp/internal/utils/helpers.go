package utils

import "reflect"

// IsZero checks if a value is its zero value
func IsZero(v interface{}) bool {
	return reflect.ValueOf(v).IsZero()
}

// PointerTo returns a pointer to the given value
func PointerTo[T any](v T) *T {
	return &v
}

// SliceContains checks if a slice contains a value
func SliceContains[T comparable](slice []T, item T) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
