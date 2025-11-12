package comparator

// ComparatorFunc defines a generic comparison function.
type ComparatorFunc[T any] func(a, b T) int