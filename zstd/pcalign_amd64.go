//go:build go1.23

package zstd

// Go 1.22 accepts PCALIGN but its assembler crashes while building the
// generated row matchers. Enable the hints here starting with Go 1.23.
const hasPCAlign = 1
