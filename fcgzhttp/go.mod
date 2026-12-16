module github.com/metacubex/fastcompress/fcgzhttp

go 1.20

require github.com/metacubex/fastcompress v0.2.10

// Builds and tests against the code in this repository. A module that
// requires fcgzhttp gets the fastcompress version required above, or a
// later one.
replace github.com/metacubex/fastcompress => ../
