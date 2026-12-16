//go:build !go1.24

package zstd

import (
	"math/bits"
	"sync"
)

// Go versions without weak pointers use sync.Pool. Separate power-of-two
// classes keep a small request from retaining a much larger buffer. Idle
// buffers can survive one more GC cycle than with weak pointers.
var largeOutPools [28]sync.Pool

func getLargeOut(n int) *[]byte {
	if v := largeOutPools[bits.Len(uint(n-1))].Get(); v != nil {
		if p := v.(*[]byte); len(*p) >= n {
			return p
		}
	}
	return nil
}

func putLargeOut(p *[]byte) {
	largeOutPools[bits.Len(uint(cap(*p)-1))].Put(p)
}
