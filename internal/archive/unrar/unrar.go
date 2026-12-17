// Package unrar is a small cgo binding to the RARLAB UnRAR library
// (third_party/unrar, built from source with the Go toolchain alone).
//
// It deliberately exposes only the streaming subset gonzbd needs: archive
// entries are decoded in memory (RAR_TEST) and handed to Go in chunks, so
// UnRAR itself never creates a file. All output paths are decided by the
// caller; see package archive.
package unrar

/*
#cgo CXXFLAGS: -std=c++11 -O2 -w -DRARDLL -DSILENT -D_FILE_OFFSET_BITS=64 -D_LARGEFILE_SOURCE
#include <stdlib.h>
#include "gz.h"
*/
import "C"

import (
	"fmt"
	"runtime/cgo"
	"time"
	"unsafe"
)

// ERAR_* result codes from UnRAR's dll.hpp.
const (
	ErrEndArchive      = 10
	ErrNoMemory        = 11
	ErrBadData         = 12
	ErrBadArchive      = 13
	ErrUnknownFormat   = 14
	ErrOpen            = 15
	ErrCreate          = 16
	ErrClose           = 17
	ErrRead            = 18
	ErrWrite           = 19
	ErrSmallBuf        = 20
	ErrUnknown         = 21
	ErrMissingPassword = 22
	ErrReference       = 23
	ErrBadPassword     = 24
	ErrLargeDict       = 25
	ErrUserLimit       = 26
)

// Operations for Process.
const (
	OpSkip = 0
	OpTest = 1
)

// Archive-level flags (ROADF_*).
const (
	FlagVolume       = 0x0001
	FlagComment      = 0x0002
	FlagLock         = 0x0004
	FlagSolid        = 0x0008
	FlagNewNumbering = 0x0010
	FlagSigned       = 0x0020
	FlagRecovery     = 0x0040
	FlagEncHeaders   = 0x0080
	FlagFirstVolume  = 0x0100
)

// Entry flags (RHDF_*).
const (
	entrySplitBefore = 0x01
	entrySplitAfter  = 0x02
	entryEncrypted   = 0x04
	entrySolid       = 0x10
	entryDirectory   = 0x20
)

// Redirection types (FSREDIR_*), for link entries.
const (
	RedirNone = iota
	RedirUnixSymlink
	RedirWinSymlink
	RedirJunction
	RedirHardlink
	RedirFileCopy
)

// Error is a failed UnRAR call carrying its ERAR_* code.
type Error struct {
	Code int
	Op   string
}

func (e *Error) Error() string {
	return fmt.Sprintf("unrar: %s: %s (code %d)", e.Op, codeText(e.Code), e.Code)
}

func codeText(c int) string {
	switch c {
	case ErrNoMemory:
		return "out of memory"
	case ErrBadData:
		return "data error (checksum or corrupt data)"
	case ErrBadArchive:
		return "not a valid RAR archive or damaged headers"
	case ErrUnknownFormat:
		return "unknown archive format"
	case ErrOpen:
		return "cannot open file or volume"
	case ErrCreate:
		return "cannot create file"
	case ErrRead:
		return "read error"
	case ErrWrite:
		return "write error"
	case ErrMissingPassword:
		return "password required"
	case ErrBadPassword:
		return "wrong password"
	case ErrLargeDict:
		return "dictionary too large"
	case ErrUserLimit:
		return "resource limit exceeded"
	case ErrReference:
		return "bad reference to a missing file"
	}
	return "unknown error"
}

// Header describes one archive entry.
type Header struct {
	Name        string // as stored, UTF-8; separators are the archive's own
	RedirName   string // link target for link entries
	RedirType   int
	Dir         bool
	SplitBefore bool // continues from the previous volume
	SplitAfter  bool // continues in the next volume
	Encrypted   bool
	Solid       bool
	HostUnix    bool
	PackSize    uint64
	UnpSize     uint64
	Attr        uint32 // host attributes (unix mode bits when HostUnix)
	CRC32       uint32
	MTime       time.Time // zero when absent
	UnpVer      uint32
	DictKB      uint32 // dictionary size the entry needs, in KiB
}

// Handler receives UnRAR's callbacks. Errors returned abort the operation and
// are returned from the call that triggered them.
type Handler interface {
	// Data receives a chunk of the entry being processed. The slice is only
	// valid during the call.
	Data(p []byte) error
	// NextVolume is asked for the next volume of a multi-volume archive. name
	// is the path UnRAR expects; return it or another path.
	NextVolume(name string) (string, error)
}

// VolumeNotifier is an optional part of a Handler: it is told the path of each
// volume UnRAR opens, including the ones it finds without asking.
type VolumeNotifier interface {
	VolumeOpened(name string)
}

// Options configure Open.
type Options struct {
	Password string // empty means none
}

// UnRAR keeps parser state in process-wide globals, so only one archive may be
// open at a time. Open takes this slot and Close releases it.
var slot = make(chan struct{}, 1)

// Archive is an open RAR archive.
type Archive struct {
	ctx    unsafe.Pointer
	handle cgo.Handle
	h      Handler
	flags  uint32
	cbErr  error // error raised by Handler, preserved across UnRAR's own codes
	closed bool
}

// Open opens the first volume of a RAR archive. The path must be UTF-8.
func Open(path string, h Handler, o Options) (*Archive, error) {
	slot <- struct{}{}
	a := &Archive{h: h}
	a.handle = cgo.NewHandle(a)
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	var cpass *C.char
	if o.Password != "" {
		cpass = C.CString(o.Password)
		defer C.free(unsafe.Pointer(cpass))
	}
	var result, flags C.uint
	ctx := C.gz_open(cpath, cpass, C.uintptr_t(a.handle), &result, &flags)
	if ctx == nil {
		a.handle.Delete()
		<-slot
		if a.cbErr != nil {
			return nil, a.cbErr
		}
		return nil, &Error{Code: int(result), Op: "open"}
	}
	a.ctx = ctx
	a.flags = uint32(flags)
	return a, nil
}

// Flags returns the archive-level ROADF_* flags.
func (a *Archive) Flags() uint32 { return a.flags }

// Has reports whether every flag in f is set.
func (a *Archive) Has(f uint32) bool { return a.flags&f == f }

// Next reads the next entry header. It returns io.EOF-like ErrEndArchive as an
// *Error with Code ErrEndArchive at the end; use IsEnd to test for it.
func (a *Archive) Next() (*Header, error) {
	var h C.gz_header
	rc := int(C.gz_read_header(a.ctx, &h))
	if rc != 0 {
		if a.cbErr != nil {
			return nil, a.cbErr
		}
		return nil, &Error{Code: rc, Op: "read header"}
	}
	hd := &Header{
		Name:        C.GoStringN(h.name, C.int(h.name_len)),
		RedirName:   C.GoStringN(h.redir, C.int(h.redir_len)),
		RedirType:   int(h.redir_type),
		Dir:         h.flags&entryDirectory != 0,
		SplitBefore: h.flags&entrySplitBefore != 0,
		SplitAfter:  h.flags&entrySplitAfter != 0,
		Encrypted:   h.flags&entryEncrypted != 0,
		Solid:       h.flags&entrySolid != 0,
		HostUnix:    h.host_os == 3, // HOST_UNIX
		PackSize:    uint64(h.pack_size),
		UnpSize:     uint64(h.unp_size),
		Attr:        uint32(h.file_attr),
		CRC32:       uint32(h.file_crc),
		UnpVer:      uint32(h.unp_ver),
		DictKB:      uint32(h.dict_kb),
	}
	if h.mtime_win != 0 {
		// FILETIME counts 100 ns ticks since 1601-01-01.
		const epochDiff = 116444736000000000
		if t := uint64(h.mtime_win); t >= epochDiff {
			hd.MTime = time.Unix(0, int64(t-epochDiff)*100).UTC()
		}
	}
	return hd, nil
}

// IsEnd reports whether err means there are no more entries.
func IsEnd(err error) bool {
	e, ok := err.(*Error) //nolint:errorlint // concrete type returned by Next
	return ok && e.Code == ErrEndArchive
}

// Process runs op on the entry last returned by Next. OpTest decodes the data,
// verifies its checksum and delivers it through Handler.Data; OpSkip moves on.
func (a *Archive) Process(op int) error {
	a.cbErr = nil
	rc := int(C.gz_process(a.ctx, C.int(op)))
	if a.cbErr != nil {
		return a.cbErr
	}
	if rc != 0 {
		return &Error{Code: rc, Op: "process"}
	}
	return nil
}

// Close releases the archive.
func (a *Archive) Close() error {
	if a.closed {
		return nil
	}
	a.closed = true
	C.gz_close(a.ctx)
	a.handle.Delete()
	<-slot
	return nil
}

//export goUnrarEvent
func goUnrarEvent(user C.uintptr_t, msg C.uint, p1 unsafe.Pointer, p2 C.long) (ret C.int) {
	a := cgo.Handle(user).Value().(*Archive)
	defer func() {
		if r := recover(); r != nil {
			a.cbErr = fmt.Errorf("unrar: panic in callback: %v", r)
			ret = -1
		}
	}()
	switch msg {
	case 1: // UCM_PROCESSDATA
		if p2 > 0 {
			if err := a.h.Data(unsafe.Slice((*byte)(p1), int(p2))); err != nil {
				a.cbErr = err
				return -1
			}
		}
		return 1
	case 3: // UCM_CHANGEVOLUMEW
		buf := unsafe.Slice((*uint32)(p1), 0x10000)
		name := wideToString(buf)
		if p2 != 0 { // RAR_VOL_NOTIFY: nothing to decide
			if n, ok := a.h.(VolumeNotifier); ok {
				n.VolumeOpened(name)
			}
			return 1
		}
		next, err := a.h.NextVolume(name)
		if err != nil {
			a.cbErr = err
			return -1
		}
		if next != name {
			writeWide(buf, next)
		}
		return 1
	}
	return 0
}

func wideToString(w []uint32) string {
	rs := make([]rune, 0, 64)
	for _, c := range w {
		if c == 0 {
			break
		}
		rs = append(rs, rune(c))
	}
	return string(rs)
}

func writeWide(dst []uint32, s string) {
	i := 0
	for _, r := range s {
		if i >= len(dst)-1 {
			break
		}
		dst[i] = uint32(r)
		i++
	}
	dst[i] = 0
}
