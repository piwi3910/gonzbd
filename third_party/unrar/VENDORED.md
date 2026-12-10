# UnRAR (vendored)

- Source: https://www.rarlab.com/rar/unrarsrc-7.2.7.tar.gz
- Version: UnRAR 7.23 (`version.hpp`: 7.23, released 2026-06-27, not a beta).
  The newest tarball on https://www.rarlab.com/rar_add.htm is
  `unrarsrc-7.3.2.tar.gz`, but that is UnRAR 7.30 beta 2 (`RARVER_BETA 2`);
  we vendor the newest stable release instead, because this library parses
  untrusted input. Move to
  7.30 once it is final.
- License: the UnRAR license in `license.txt` (freeware; may be used in any
  software to handle RAR archives, but not to create RAR-compatible archivers or
  re-create the RAR compression algorithm; the paragraph from "UnRAR source
  code" onward must stay in the license or documentation and in the source
  comments). `acknow.txt` lists third-party code inside UnRAR. The product
  decision to use it is GONZBD-ADR-4.
- Used by: `internal/archive/unrar` (stories GONZBD-49, GONZBD-56).

## What is vendored

Every `*.cpp` and `*.hpp` from the tarball plus `license.txt`, `readme.txt` and
`acknow.txt`, unmodified. Left out: `makefile`, Visual Studio project files,
`dll.def`, `dll_nocrypt.def`, `dll.rc`. `.clang-format` here is ours: it turns
formatting off so the commit gate leaves the upstream files alone.

Do not reformat or edit these files. To update, replace them from a new upstream
tarball and update the version above.

## How it is built

There is no Makefile step; `go build` compiles it through cgo, like
`third_party/rapidyenc`. `internal/archive/unrar/u_*.cpp` are one-line wrappers
that `#include` one upstream source each. They mirror the object list of
upstream's `lib` target (`OBJECTS` plus `LIB_OBJ` in `makefile`), so the result
is UnRAR's DLL build (`dll.cpp`, `-DRARDLL`). Flags are set in
`internal/archive/unrar/unrar.go`:
`-std=c++11 -O2 -DRARDLL -DSILENT -D_FILE_OFFSET_BITS=64 -D_LARGEFILE_SOURCE`.

Deviations from upstream's build:

- `-DRAR_SMP` is not defined. UnRAR then decodes on the calling thread and
  never starts its own, which keeps all work inside the supervised worker
  process and avoids pthread glue. Single-threaded decode is slower for large
  RAR5 archives; revisit with a benchmark if extraction becomes the bottleneck.
- No CPU-specific flags (`-march=...+crypto`). RAR5 key derivation and BLAKE2
  use their portable code paths.
- `-fPIC` is not needed (static link into the Go binary).
- `recvol*.cpp`, `rs.cpp` (recovery volumes, `.rev`) are not built: the DLL
  build does not include them and PAR2 is the repair mechanism.

`internal/archive/unrar/gz.cpp` is our own small C++ file that wraps the DLL
API (`dll.hpp`) behind plain C so Go never handles UnRAR's packed structs or
`wchar_t` buffers.

## Updating

Go's build cache does not track headers and sources included from outside the
package directory. After replacing files here, change the version in the first
comment line of every `internal/archive/unrar/u_*.cpp` wrapper (they name the
UnRAR version) so cgo recompiles them; otherwise a stale object can stay in the
cache. Then run `go test -race ./internal/archive/...` on amd64 and arm64.
