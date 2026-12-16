module github.com/metacubex/fastcompress/bench/fcgzhttp

go 1.25

require (
	github.com/klauspost/compress v1.20.5
	github.com/metacubex/fastcompress/fcgzhttp v0.2.0
)

require github.com/metacubex/fastcompress v0.2.10 // indirect

// Benchmarks the code in this repository. Kept in this nested module so
// that neither the root module nor fcgzhttp depends on klauspost/compress.
replace (
	github.com/metacubex/fastcompress => ../..
	github.com/metacubex/fastcompress/fcgzhttp => ../../fcgzhttp
)
