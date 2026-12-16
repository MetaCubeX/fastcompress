//go:build go1.24

package zstd

import "runtime"

func registerHugeCleanup(c *cctx, h *hugeTables) {
	runtime.AddCleanup(c, (*hugeTables).free, h)
}
