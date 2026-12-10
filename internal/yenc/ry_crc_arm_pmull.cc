// Stub build of upstream rapidyenc src/crc_arm_pmull.cc for targets other than
// arm64. On arm64 the real kernel is built with its ISA flags in
// internal/isa/*. See third_party/rapidyenc/VENDORED.md.

#if !defined(__aarch64__)
#include "../../third_party/rapidyenc/src/crc_arm_pmull.cc"
#endif
