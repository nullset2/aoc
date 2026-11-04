package aoc

// Number is the set of numeric types accepted by the generic helpers below.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Abs returns the absolute value of x.
func Abs[T Number](x T) T {
	if x < 0 {
		return -x
	}
	return x
}

// Sum returns the sum of values.
func Sum[T Number](values []T) T {
	var total T
	for _, value := range values {
		total += value
	}
	return total
}

// Product returns the product of values.
func Product[T Number](values []T) T {
	if len(values) == 0 {
		return 0
	}
	product := values[0]
	for _, value := range values[1:] {
		product *= value
	}
	return product
}
