// PCALIGN on amd64 was added in Go 1.22. On earlier assemblers only
// the alignment hint is omitted, leaving the same loop instructions.
#include "go_asm.h"
#ifdef const_hasPCAlign
#define ALIGN(n) PCALIGN $n
#else
#define ALIGN(n)
#endif
