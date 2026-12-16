package zstd

import (
	"math/bits"
	"sync"
)

// maxPooledOut is the largest worst-case output (compressBound) that
// EncodeAll compresses into a pooled scratch buffer.
const maxPooledOut = 1 << 27

// smallPooledOut is the largest scratch buffer kept in outPools. Larger
// ones are held weakly on Go 1.24+ and pooled by size on older versions.
const smallPooledOut = 1 << 16

// outPools recycles the scratch buffers of up to smallPooledOut bytes that
// EncodeAll compresses into when the caller's dst has no room for the worst
// case (typically dst == nil). outPools[c] holds buffers of exactly 1<<c
// bytes. The pools are shared by all Encoders and emptied by the garbage
// collector.
var outPools [17]sync.Pool

// getPooledOut returns a scratch buffer of at least n bytes (0 < n <=
// maxPooledOut), whose contents are unspecified.
func getPooledOut(n int) *[]byte {
	if n <= smallPooledOut {
		c := bits.Len(uint(n - 1))
		if v := outPools[c].Get(); v != nil {
			return v.(*[]byte)
		}
		b := make([]byte, 1<<c)
		return &b
	}
	if p := getLargeOut(n); p != nil {
		return p
	}
	b := make([]byte, largeOutSize(n))
	return &b
}

// largeOutSize rounds n (> smallPooledOut) up to a multiple of 1/8 of the
// power of two below it: at most 12.5% more than n.
func largeOutSize(n int) int {
	step := 1 << (bits.Len(uint(n-1)) - 4)
	return (n + step - 1) &^ (step - 1)
}

// putPooledOut returns a buffer from getPooledOut to its pool.
func putPooledOut(p *[]byte) {
	if cap(*p) <= smallPooledOut {
		outPools[bits.Len(uint(cap(*p)-1))].Put(p)
		return
	}
	putLargeOut(p)
}
