//go:build go1.22

// Package rand supplies deterministic math/rand/v2 PCG streams for tests
// and benchmarks on all supported Go versions.
package rand

import "math/rand/v2"

type Rand = rand.Rand

func NewPCG(hi, lo uint64) *rand.PCG { return rand.NewPCG(hi, lo) }
func New(p *rand.PCG) *Rand          { return rand.New(p) }
