package rand

import (
	"math"
	"reflect"
	"testing"
)

// These values come from math/rand/v2 with the same seed and call order.
// They keep the Go 1.20 and 1.21 test corpora in sync with newer versions.
func TestPCGStream(t *testing.T) {
	r := New(NewPCG(1, 2))
	got := [...]uint64{
		r.Uint64(),
		uint64(r.Uint32()),
		uint64(r.IntN(64)),
		uint64(r.IntN(100000)),
		uint64(r.Uint32N(1000)),
		r.Uint64N(1<<63 + 1),
		math.Float64bits(r.Float64()),
	}
	want := [...]uint64{
		0xc4f5a58656eef510, 0x9dcec3ad, 8, 79659, 234,
		0x3ffd1bc0214e693c, 0x3fd5a4c4d6385f1c,
	}
	if got != want {
		t.Errorf("PCG stream = %x, want %x", got, want)
	}
	if p := r.Perm(10); !reflect.DeepEqual(p, []int{4, 8, 6, 2, 0, 5, 3, 7, 9, 1}) {
		t.Errorf("unexpected permutation %v", p)
	}
}
