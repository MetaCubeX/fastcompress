//go:build !go1.24

package zstd

import "runtime"

func registerHugeCleanup(_ *cctx, h *hugeTables) {
	// The match state owns h for the lifetime of the mappings. Finalize
	// h itself because a cctx can contain cycles and h has no back edge.
	runtime.SetFinalizer(h, (*hugeTables).free)
}
