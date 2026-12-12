package yenc

/*
#cgo CFLAGS: -O3 -w
#cgo CXXFLAGS: -DRAPIDYENC_DISABLE_ENCODE=1 -DYENC_DISABLE_CRCUTIL=1 -O3 -fno-exceptions -fno-rtti -w
#include "glue.h"
*/
import "C"

import (
	"sync"
	"sync/atomic"
	"unsafe"
)

// cgoCalls counts calls into C that process article data. DecodeArticle makes
// exactly one per article; TestOneCgoCallPerArticle holds it to that.
var cgoCalls atomic.Int64

var initOnce sync.Once

func initRapidyenc() { initOnce.Do(func() { C.gonzbd_yenc_init() }) }

// decodeData decodes the yEnc data lines in src into dst and returns the
// number of bytes written and their CRC32. dst must have room for len(src)
// bytes and at least one byte, so that its address is valid. It is one cgo
// call; C keeps no reference to either slice after it returns, and the caller
// owns both for the duration, so a pooled buffer cannot be reused in flight.
func decodeData(src, dst []byte) (n int, crc uint32) {
	initRapidyenc()
	cgoCalls.Add(1)
	r := C.gonzbd_yenc_decode(unsafe.Pointer(unsafe.SliceData(src)), C.size_t(len(src)), unsafe.Pointer(unsafe.SliceData(dst)))
	return int(r.n), uint32(r.crc)
}

// kernels reports the rapidyenc decode and CRC kernel ids (RYKERN_*).
func kernels() (decode, crc int) {
	initRapidyenc()
	return int(C.gonzbd_yenc_decode_kernel()), int(C.gonzbd_yenc_crc_kernel())
}

// incResult is what one incremental decode call reports.
type incResult struct {
	consumed, n int
	chunkCRC    uint32 // CRC32 of the n decoded bytes
	crc         uint32 // running CRC32
	end         int    // endNone, endControl or endArticle
	state       int    // decoder state for the next call
}

const (
	endNone    = 0
	endControl = 1 // \r\n=y found
	endArticle = 2 // \r\n.\r\n found
)

// decodeInc decodes the raw NNTP bytes in buf (len >= 1) in place, one cgo
// call. The decoded bytes are buf[:n].
func decodeInc(buf []byte, state int, crc uint32) incResult {
	initRapidyenc()
	cgoCalls.Add(1)
	r := C.gonzbd_yenc_decode_inc(unsafe.Pointer(unsafe.SliceData(buf)), C.size_t(len(buf)), C.int(state), C.uint32_t(crc))
	return incResult{consumed: int(r.consumed), n: int(r.n), chunkCRC: uint32(r.chunk_crc), crc: uint32(r.crc), end: int(r.end), state: int(r.state)}
}

// CRC32 returns the IEEE CRC32 of p (the vendored hardware-assisted one).
func CRC32(p []byte) uint32 {
	if len(p) == 0 {
		return 0
	}
	initRapidyenc()
	return uint32(C.gonzbd_yenc_crc(unsafe.Pointer(unsafe.SliceData(p)), C.size_t(len(p))))
}
