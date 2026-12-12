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

typedef struct {
  size_t consumed;    /* input bytes processed */
  size_t n;           /* decoded bytes, written over the start of buf */
  uint32_t chunk_crc; /* CRC32 of those bytes alone */
  uint32_t crc;       /* running CRC32: the input crc extended by those bytes */
  int end;            /* 0 none, 1 \r\n=y found, 2 \r\n.\r\n found */
  int state;          /* decoder state to pass to the next call */
} gonzbd_yenc_inc_result;

/*
 * Incremental raw (NNTP, dot-stuffed) decode of buf[0:len) in place, stopping
 * at a yEnc control line or the end of the article. len must be at least 1.
 */
gonzbd_yenc_inc_result gonzbd_yenc_decode_inc(void *buf, size_t len, int state,
                                              uint32_t crc);

/* Kernel/ISA ids as in rapidyenc.h (RYKERN_*). */
int gonzbd_yenc_decode_kernel(void);
int gonzbd_yenc_crc_kernel(void);

uint32_t gonzbd_yenc_crc(const void *p, size_t len);

#endif
