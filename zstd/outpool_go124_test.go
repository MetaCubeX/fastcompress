//go:build go1.24

package zstd

import (
	"runtime"
	"runtime/debug"
	"testing"
	"weak"
)

// TestEncodeAllLargeScratchWeak: a scratch buffer larger than
// smallPooledOut is reused by the next call until a garbage collection,
// which frees it instead of keeping it live (it is held weakly).
func TestEncodeAllLargeScratchWeak(t *testing.T) {
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	runtime.GC()
	n := compressBound(1 << 20)
	p := getPooledOut(n)
	if len(*p) < n {
		t.Fatalf("getPooledOut(%d) gives %d bytes", n, len(*p))
	}
	putPooledOut(p)
	if q := getPooledOut(n - 1000); q != p {
		t.Errorf("a slightly smaller request does not reuse the idle buffer")
	} else {
		putPooledOut(q)
	}
	if q := getLargeOut(4 * n); q != nil {
		t.Errorf("a request for 4x more bytes takes a %d byte buffer", cap(*q))
	}
	if q := getLargeOut(n / 4); q != nil {
		t.Errorf("a request for 4x fewer bytes takes a %d byte buffer", cap(*q))
	}
	wp := weak.Make(p)
	p = nil
	runtime.GC()
	if wp.Value() != nil {
		t.Errorf("an idle scratch buffer survives a collection")
	}
}
