#include "glue.h"

#include "../../third_party/rapidyenc/rapidyenc.h"

void gonzo_yenc_init(void) {
  rapidyenc_decode_init();
  rapidyenc_crc_init();
}

gonzo_yenc_result gonzo_yenc_decode(const void *src, size_t len, void *dst) {
  gonzo_yenc_result r;
  /* is_raw=0: the input is already NNTP dot-unstuffed. */
  r.n = rapidyenc_decode_ex(0, src, dst, len, NULL);
  r.crc = rapidyenc_crc(dst, r.n, 0);
  return r;
}

gonzo_yenc_inc_result gonzo_yenc_decode_inc(void *buf, size_t len, int state,
                                            uint32_t crc) {
  gonzo_yenc_inc_result r;
  RapidYencDecoderState st = (RapidYencDecoderState)state;
  const void *src = buf;
  void *dst = buf;
  /* Raw NNTP mode: dot-unstuffs and stops at \r\n=y or \r\n.\r\n. Decodes
   * in place (src and dst start at the same address, which the library
   * documents as allowed). */
  r.end = (int)rapidyenc_decode_incremental(&src, &dst, len, &st);
  r.state = (int)st;
  r.consumed = (size_t)((const char *)src - (const char *)buf);
  r.n = (size_t)((char *)dst - (char *)buf);
  r.chunk_crc = r.n ? rapidyenc_crc(buf, r.n, 0) : 0;
  r.crc = r.n ? rapidyenc_crc_combine(crc, r.chunk_crc, r.n) : crc;
  return r;
}

int gonzo_yenc_decode_kernel(void) { return rapidyenc_decode_kernel(); }

int gonzo_yenc_crc_kernel(void) { return rapidyenc_crc_kernel(); }

uint32_t gonzo_yenc_crc(const void *p, size_t len) {
  return rapidyenc_crc(p, len, 0);
}
