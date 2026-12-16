//go:build !go1.22

// Package rand supplies deterministic math/rand/v2 PCG streams for tests
// and benchmarks on all supported Go versions.
package rand

import "math/bits"

// Rand implements the PCG-DXSM stream and the sampling operations used by
// the test corpus. Changing the stream would change the regression inputs.
type Rand struct {
	hi, lo uint64
}

func NewPCG(hi, lo uint64) *Rand { return &Rand{hi, lo} }
func New(p *Rand) *Rand          { return p }

func (r *Rand) Uint64() uint64 {
	// Advance the 128-bit linear congruential generator modulo 2^128.
	const mulHi, mulLo = 2549297995355413924, 4865540595714422341
	const incHi, incLo = 6364136223846793005, 1442695040888963407
	hi, lo := bits.Mul64(r.lo, mulLo)
	hi += r.hi*mulLo + r.lo*mulHi
	var carry uint64
	r.lo, carry = bits.Add64(lo, incLo, 0)
	r.hi = hi + incHi + carry

	// DXSM output permutation.
	x := (r.hi ^ (r.hi >> 32)) * 0xda942042e4dd58b5
	return (x ^ (x >> 48)) * (r.lo | 1)
}

func (r *Rand) Uint32() uint32 { return uint32(r.Uint64() >> 32) }

func (r *Rand) Float64() float64 {
	return float64(r.Uint64()&(1<<53-1)) / (1 << 53)
}

func (r *Rand) Uint64N(n uint64) uint64 {
	if n == 0 {
		panic("invalid bound")
	}
	if n&(n-1) == 0 {
		return r.Uint64() & (n - 1)
	}
	// Lemire's multiply-high method with rejection to avoid modulo bias.
	for {
		hi, lo := bits.Mul64(r.Uint64(), n)
		if lo >= n || lo >= -n%n {
			return hi
		}
	}
}

func (r *Rand) Uint32N(n uint32) uint32 { return uint32(r.Uint64N(uint64(n))) }

func (r *Rand) IntN(n int) int {
	if n <= 0 {
		panic("invalid bound")
	}
	return int(r.Uint64N(uint64(n)))
}

func (r *Rand) Shuffle(n int, swap func(int, int)) {
	for i := n - 1; i > 0; i-- {
		swap(i, r.IntN(i+1))
	}
}

func (r *Rand) Perm(n int) []int {
	p := make([]int, n)
	for i := range p {
		p[i] = i
	}
	r.Shuffle(n, func(i, j int) { p[i], p[j] = p[j], p[i] })
	return p
}
