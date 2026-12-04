package tools

// Map returns f applied to every element, e.g. Map(lines, strconv.Itoa) or Map(chars, strings.ToUpper).
func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

// Filter returns the elements where keep is true, in their original order.
func Filter[T any](xs []T, keep func(T) bool) []T {
	var out []T
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

// Reduce folds the slice into one value starting from init, e.g. a sum: Reduce(xs, 0, func(acc, x int) int { return acc + x }).
func Reduce[T, A any](xs []T, init A, f func(A, T) A) A {
	acc := init
	for _, x := range xs {
		acc = f(acc, x)
	}
	return acc
}
