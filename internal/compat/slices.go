package compat

import "sort"

// The remaining slice operations are used only by tests and test data generators.
func Concat[T any](parts ...[]T) []T {
	n := 0
	for _, p := range parts {
		n += len(p)
		if n < 0 {
			panic("concatenated slice too large")
		}
	}
	var out []T
	if n > 0 {
		out = make([]T, 0, n)
	}
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func Repeat[T any](s []T, n int) []T {
	if n < 0 || n > 0 && len(s) > int(^uint(0)>>1)/n {
		panic("invalid repeat count")
	}
	out := make([]T, len(s)*n)
	for i := 0; i < len(out); i += len(s) {
		copy(out[i:], s)
	}
	return out
}

func Equal[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	for i, x := range a {
		if x != b[i] {
			return false
		}
	}
	return true
}

func Index[T comparable](s []T, v T) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}

func Contains[T comparable](s []T, v T) bool { return Index(s, v) >= 0 }

func ContainsFunc[T any](s []T, match func(T) bool) bool {
	for _, v := range s {
		if match(v) {
			return true
		}
	}
	return false
}

func Reverse[T any](s []T) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func Sort[T Integer](s []T) {
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
}

func SliceMax[T Integer](s []T) T {
	m := s[0]
	for _, x := range s[1:] {
		m = Max(m, x)
	}
	return m
}
