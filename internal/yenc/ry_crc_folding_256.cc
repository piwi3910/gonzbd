// Stub build of upstream rapidyenc src/crc_folding_256.cc for targets other
// than amd64. On amd64 the real kernel is built with its ISA flags in
// internal/isa/*. See third_party/rapidyenc/VENDORED.md.

#if !defined(__x86_64__)
#include "../../third_party/rapidyenc/src/crc_folding_256.cc"
#endif
