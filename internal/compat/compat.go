// Package compat provides the subset of newer Go APIs used by the codecs
// and their tests on Go 1.20.
package compat

type Integer interface {
	~int | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func Min[T Integer](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func Max[T Integer](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Clear[T any](s []T) {
	var zero T
	for i := range s {
		s[i] = zero
	}
}

// Grow reserves n more elements without changing the length or discarding
// data in the spare capacity.
func Grow[T any](s []T, n int) []T {
	if n < 0 {
		panic("negative growth")
	}
	if extra := n - (cap(s) - len(s)); extra > 0 {
		s = append(s[:cap(s)], make([]T, extra)...)[:len(s)]
	}
	return s
}

func Clone[S ~[]T, T any](s S) S {
	if s == nil {
		return nil
	}
	return append(S{}, s...)
}

func Clip[T any](s []T) []T { return s[:len(s):len(s)] }
