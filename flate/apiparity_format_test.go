package flate_test

import (
	stdflate "compress/flate"
	"reflect"

	pkg "github.com/vahid-sohrabloo/fastcompress/flate"
)

// Package-specific parts of the shared API parity tests in apiparity_test.go.

// stdPath is the standard library package this package replaces.
const stdPath = "compress/flate"

// ourPath is the import path of this package.
const ourPath = "github.com/vahid-sohrabloo/fastcompress/flate"

// apiExtras lists every exported identifier ("Name") and member ("Type.Name")
// of this package that the standard library's flate does not have, with the
// reason it exists. Anything exported that is neither in the standard
// library nor here fails TestAPIParity.
var apiExtras = map[string]string{
	// libdeflate's levels above the standard library's 9 (near-optimal
	// parsing) and the largest accepted level.
	"Level10":  "libdeflate level 10 (near-optimal parsing)",
	"Level11":  "libdeflate level 11 (near-optimal parsing)",
	"Level12":  "libdeflate level 12 (near-optimal parsing)",
	"MaxLevel": "largest accepted level (Level12)",

	// Whole-buffer API (libdeflate_compress / libdeflate_decompress style).
	"CompressBound":                    "libdeflate_*_compress_bound: worst-case compressed size",
	"Compressor":                       "whole-buffer compressor (libdeflate_compressor)",
	"NewCompressor":                    "libdeflate_alloc_compressor",
	"Compressor.AppendCompress":        "whole-buffer compress appending to a slice",
	"Compressor.Compress":              "libdeflate_*_compress into a caller buffer",
	"Compressor.CompressBound":         "per-level compress bound",
	"Compressor.Level":                 "the Compressor's level",
	"Compressor.SetSkipIncompressible": "opt-in: store incompressible data without the match search",
	"Compressor.SkipIncompressible":    "whether SetSkipIncompressible is on",
	"Writer.SetSkipIncompressible":     "opt-in: store incompressible data without the match search",
	"Writer.SkipIncompressible":        "whether SetSkipIncompressible is on",
	"Compressor.SetSmallInputTuning":   "opt-in: faster levels 1-4 up to 64 KiB (level 1: own search), output may differ",
	"Compressor.SmallInputTuning":      "whether SetSmallInputTuning is on",
	"Writer.SetSmallInputTuning":       "opt-in: faster levels 1-4 up to 64 KiB (level 1: own search), output may differ",
	"Writer.SmallInputTuning":          "whether SetSmallInputTuning is on",
	"Decompressor":                     "whole-buffer decompressor (libdeflate_decompressor)",
	"NewDecompressor":                  "libdeflate_alloc_decompressor",
	"Decompressor.AppendDecompress":    "whole-buffer decompress into a growing slice (unknown size)",
	"Decompressor.Decompress":          "libdeflate_*_decompress with the exact size",
	"Decompressor.DecompressEx":        "libdeflate_*_decompress_ex (consumed and produced sizes)",
	"Decompressor.MaxOutput":           "AppendDecompress output limit (decompression-bomb guard)",
	"Decompressor.SetMaxOutput":        "sets the AppendDecompress output limit",
	"DefaultMaxOutput":                 "default AppendDecompress output limit",

	// Whole-buffer API errors (libdeflate result codes), shared by flate,
	// gzip and zlib.
	"ErrBadData":           "LIBDEFLATE_BAD_DATA",
	"ErrShortOutput":       "LIBDEFLATE_SHORT_OUTPUT",
	"ErrInsufficientSpace": "LIBDEFLATE_INSUFFICIENT_SPACE",
	"ErrShortBuffer":       "Compress: dst smaller than the compressed data",
	"ErrInvalidLevel":      "NewCompressor: level outside -1..12",
	"ErrOutputLimit":       "AppendDecompress: output limit exceeded",
}

// reflectPairs maps each exported function, variable and type of the
// standard library's flate to {standard library, ours}: functions as values,
// variables as pointers, types as reflect.Type.
var reflectPairs = map[string][2]any{
	"NewReader":         {stdflate.NewReader, pkg.NewReader},
	"NewReaderDict":     {stdflate.NewReaderDict, pkg.NewReaderDict},
	"NewWriter":         {stdflate.NewWriter, pkg.NewWriter},
	"NewWriterDict":     {stdflate.NewWriterDict, pkg.NewWriterDict},
	"CorruptInputError": {reflect.TypeOf((*stdflate.CorruptInputError)(nil)).Elem(), reflect.TypeOf((*pkg.CorruptInputError)(nil)).Elem()},
	"InternalError":     {reflect.TypeOf((*stdflate.InternalError)(nil)).Elem(), reflect.TypeOf((*pkg.InternalError)(nil)).Elem()},
	"ReadError":         {reflect.TypeOf((*stdflate.ReadError)(nil)).Elem(), reflect.TypeOf((*pkg.ReadError)(nil)).Elem()},
	"WriteError":        {reflect.TypeOf((*stdflate.WriteError)(nil)).Elem(), reflect.TypeOf((*pkg.WriteError)(nil)).Elem()},
	"Reader":            {reflect.TypeOf((*stdflate.Reader)(nil)).Elem(), reflect.TypeOf((*pkg.Reader)(nil)).Elem()},
	"Resetter":          {reflect.TypeOf((*stdflate.Resetter)(nil)).Elem(), reflect.TypeOf((*pkg.Resetter)(nil)).Elem()},
	"Writer":            {reflect.TypeOf((*stdflate.Writer)(nil)).Elem(), reflect.TypeOf((*pkg.Writer)(nil)).Elem()},
}
