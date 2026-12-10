#include "glue.h"

#include "../../third_party/rapidyenc/rapidyenc.h"

void gonzbd_yenc_init(void) {
  rapidyenc_decode_init();
  rapidyenc_crc_init();
}

gonzbd_yenc_result gonzbd_yenc_decode(const void *src, size_t len, void *dst) {
  gonzbd_yenc_result r;
  /* is_raw=0: the input is already NNTP dot-unstuffed. */
  r.n = rapidyenc_decode_ex(0, src, dst, len, NULL);
  r.crc = rapidyenc_crc(dst, r.n, 0);
  return r;
}

int gonzbd_yenc_decode_kernel(void) { return rapidyenc_decode_kernel(); }

int gonzbd_yenc_crc_kernel(void) { return rapidyenc_crc_kernel(); }
