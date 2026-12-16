module github.com/metacubex/fastcompress/bench/gzip

go 1.25

require (
	github.com/klauspost/compress v1.20.3
	github.com/metacubex/fastcompress v0.0.0
)

// ours plugs in here in Phase 2/3 (see README.md): import
// github.com/metacubex/fastcompress/<pkg> from ours.go. Kept in this nested
// module so the root module never depends on klauspost/compress.
replace github.com/metacubex/fastcompress => ../..
