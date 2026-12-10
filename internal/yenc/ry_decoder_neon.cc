// NEON decoder: the 64-bit kernel on arm64, the 32-bit file (or its stub)
// everywhere else, mirroring upstream CMakeLists.txt.
// See third_party/rapidyenc/VENDORED.md.

#if defined(__aarch64__)
#include "../../third_party/rapidyenc/src/decoder_neon64.cc"
#else
#include "../../third_party/rapidyenc/src/decoder_neon.cc"
#endif
