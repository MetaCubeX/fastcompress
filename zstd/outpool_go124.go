//go:build go1.24

package zstd

import (
	"slices"
	"sync"
	"weak"
)

// largeOut recycles the larger scratch buffers through weak pointers. A
// buffer in a sync.Pool is reachable: it survives the next collection and
// counts in the live heap that sets the heap goal, so with GOGC=100 an idle
// buffer costs about twice its size in heap. Concurrent calls of mixed
// sizes (restic: blobs of 512 KiB to 8 MiB on GOMAXPROCS goroutines) leave
// idle buffers of every size class, tens of MiB at the peak. A weakly held
// buffer is reused until the next collection, which frees it.
var largeOut struct {
	mu   sync.Mutex
	bufs []largeOutBuf // oldest first
}

// largeOutBuf is an idle buffer of largeOut and its capacity. The capacity
// is kept here so that choosing a buffer does not call Value on the others:
// during a collection's mark phase that would keep them alive.
type largeOutBuf struct {
	p   weak.Pointer[[]byte]
	cap int
}

// largeOutMax bounds the number of buffers largeOut tracks.
const largeOutMax = 64

// getLargeOut takes from largeOut the smallest buffer of n to 2n bytes (a
// larger one would hold more memory than a new one) that the garbage
// collector has not freed, or returns nil. It drops the freed ones it meets.
func getLargeOut(n int) *[]byte {
	largeOut.mu.Lock()
	defer largeOut.mu.Unlock()
	for {
		bi := -1
		for i, b := range largeOut.bufs {
			if b.cap >= n && b.cap/2 <= n && (bi < 0 || b.cap < largeOut.bufs[bi].cap) {
				bi = i
			}
		}
		if bi < 0 {
			return nil
		}
		p := largeOut.bufs[bi].p.Value()
		largeOut.bufs = slices.Delete(largeOut.bufs, bi, bi+1)
		if p != nil {
			return p
		}
	}
}

func putLargeOut(p *[]byte) {
	largeOut.mu.Lock()
	if len(largeOut.bufs) == largeOutMax {
		// Most likely freed by now, or of a size no longer asked for.
		largeOut.bufs = slices.Delete(largeOut.bufs, 0, 1)
	}
	largeOut.bufs = append(largeOut.bufs, largeOutBuf{weak.Make(p), cap(*p)})
	largeOut.mu.Unlock()
}
