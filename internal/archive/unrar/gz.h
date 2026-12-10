// Thin C interface over UnRAR's DLL API (third_party/unrar/dll.hpp). It exists
// so Go never touches UnRAR's packed structs or wchar_t buffers directly.
#ifndef GONZBD_UNRAR_GZ_H
#define GONZBD_UNRAR_GZ_H

#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef struct gz_header {
  const char *name; // UTF-8, valid until the next gz_read_header
  size_t name_len;
  const char *redir; // UTF-8 link target, valid until the next gz_read_header
  size_t redir_len;
  unsigned int flags; // RHDF_*
  unsigned int host_os;
  unsigned int file_crc;
  unsigned int unp_ver;
  unsigned int method;
  unsigned int file_attr;
  unsigned int hash_type;
  unsigned int redir_type;
  unsigned int dir_target;
  unsigned int dict_kb;
  uint64_t pack_size;
  uint64_t unp_size;
  uint64_t mtime_win; // Windows FILETIME, 0 when absent
  unsigned char hash[32];
} gz_header;

// gz_open opens path for reading. password may be NULL. user is passed back to
// goUnrarEvent. On failure it returns NULL and sets *result to an ERAR_* code.
void *gz_open(const char *path, const char *password, uintptr_t user,
              unsigned int *result, unsigned int *flags);
int gz_read_header(void *ctx, gz_header *out);
int gz_process(void *ctx, int op);
int gz_close(void *ctx);

// goUnrarEvent is implemented in Go. msg is UCM_PROCESSDATA (p1 = data,
// p2 = length) or UCM_CHANGEVOLUMEW (p1 = wchar_t name buffer, p2 = RAR_VOL_*).
extern int goUnrarEvent(uintptr_t user, unsigned int msg, void *p1, long p2);

#ifdef __cplusplus
}
#endif

#endif
