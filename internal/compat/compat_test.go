package compat

import "testing"

func TestGrow(t *testing.T) {
	buf := []int{1, 2, 3, 4}
	s := buf[:2]
	if got := Grow(s, 2); len(got) != len(s) || &got[0] != &s[0] {
		t.Fatal("Grow allocated with enough spare capacity or changed the length")
	}
	got := Grow(s, 3)
	if len(got) != len(s) || cap(got) < 5 || !Equal(got[:4], buf) {
		t.Fatal("Grow failed to preserve the buffer or reserve enough capacity")
	}
}

func TestCloneAndClear(t *testing.T) {
	if Clone([]int(nil)) != nil || Clone([]int{}) == nil {
		t.Fatal("Clone changed the nilness of the slice")
	}
	x, y := 1, 2
	src := []*int{&x, &y}
	dst := Clone(src)
	Clear(dst[1:])
	if src[1] != &y || dst[0] != &x || dst[1] != nil {
		t.Fatal("Clear changed the wrong elements or Clone shared storage")
	}
}
