package deflate

import "github.com/vahid-sohrabloo/fastcompress/internal/compat"

// Keep the Go 1.21 builtin spellings in the codec.
func min[T compat.Integer](a, b T) T { return compat.Min(a, b) }
func max[T compat.Integer](a, b T) T { return compat.Max(a, b) }
func clear[T any](s []T)             { compat.Clear(s) }
