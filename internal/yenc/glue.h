#ifndef GONZBD_YENC_GLUE_H
#define GONZBD_YENC_GLUE_H

#include <stddef.h>
#include <stdint.h>

typedef struct {
  size_t n;     /* decoded bytes written to dst */
  uint32_t crc; /* IEEE CRC32 of those bytes */
} gonzbd_yenc_result;

/* Initialises rapidyenc (CPU detection, tables). Not thread-safe: call once. */
void gonzbd_yenc_init(void);

/*
 * Decodes the yEnc data lines in src[0:len) into dst (which must have room
 * for len bytes) and CRC32s the output, in one call. Neither pointer is
 * retained.
 */
gonzbd_yenc_result gonzbd_yenc_decode(const void *src, size_t len, void *dst);

/* Kernel/ISA ids as in rapidyenc.h (RYKERN_*). */
int gonzbd_yenc_decode_kernel(void);
int gonzbd_yenc_crc_kernel(void);

#endif
