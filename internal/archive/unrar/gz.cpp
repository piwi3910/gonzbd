// Implementation of gz.h over UnRAR's DLL API. Compiled with -DRARDLL -DSILENT.

#include <wchar.h>

#include <algorithm>
#include <cstring>
#include <string>
#include <vector>

#ifndef _UNIX
#define _UNIX
#endif
#include "../../../third_party/unrar/dll.hpp"

#include "gz.h"

namespace {

const size_t kMaxName = 1 << 15; // wide characters; RAR names are far shorter

struct Ctx {
  HANDLE arc = nullptr;
  uintptr_t user = 0;
  bool has_password = false;
  std::string password;
  RARHeaderDataEx hdr;
  std::vector<wchar_t> name;
  std::vector<wchar_t> redir;
  std::string name8;
  std::string redir8;
};

void append_utf8(std::string &out, uint32_t c) {
  if (c > 0x10FFFF || (c >= 0xD800 && c <= 0xDFFF))
    c = 0xFFFD;
  if (c < 0x80) {
    out += (char)c;
  } else if (c < 0x800) {
    out += (char)(0xC0 | (c >> 6));
    out += (char)(0x80 | (c & 0x3F));
  } else if (c < 0x10000) {
    out += (char)(0xE0 | (c >> 12));
    out += (char)(0x80 | ((c >> 6) & 0x3F));
    out += (char)(0x80 | (c & 0x3F));
  } else {
    out += (char)(0xF0 | (c >> 18));
    out += (char)(0x80 | ((c >> 12) & 0x3F));
    out += (char)(0x80 | ((c >> 6) & 0x3F));
    out += (char)(0x80 | (c & 0x3F));
  }
}

std::string wide_to_utf8(const wchar_t *w) {
  std::string out;
  for (; *w; w++)
    append_utf8(out, (uint32_t)*w);
  return out;
}

// utf8_to_wide decodes lossily: invalid bytes become U+FFFD.
std::vector<wchar_t> utf8_to_wide(const char *s) {
  std::vector<wchar_t> out;
  const unsigned char *p = (const unsigned char *)s;
  while (*p) {
    uint32_t c = *p;
    int extra = 0;
    if (c < 0x80) {
      extra = 0;
    } else if ((c & 0xE0) == 0xC0) {
      c &= 0x1F;
      extra = 1;
    } else if ((c & 0xF0) == 0xE0) {
      c &= 0x0F;
      extra = 2;
    } else if ((c & 0xF8) == 0xF0) {
      c &= 0x07;
      extra = 3;
    } else {
      c = 0xFFFD;
    }
    p++;
    for (int i = 0; i < extra; i++) {
      if ((*p & 0xC0) != 0x80) {
        c = 0xFFFD;
        break;
      }
      c = (c << 6) | (*p & 0x3F);
      p++;
    }
    out.push_back((wchar_t)c);
  }
  out.push_back(0);
  return out;
}

int CALLBACK callback(UINT msg, LPARAM user, LPARAM p1, LPARAM p2) {
  Ctx *c = (Ctx *)user;
  switch (msg) {
  case UCM_NEEDPASSWORDW: {
    if (!c->has_password)
      return -1;
    std::vector<wchar_t> w = utf8_to_wide(c->password.c_str());
    wchar_t *dst = (wchar_t *)p1;
    size_t cap = (size_t)p2;
    if (w.size() > cap)
      return -1;
    memcpy(dst, w.data(), w.size() * sizeof(wchar_t));
    std::fill(w.begin(), w.end(), 0);
    return 1;
  }
  case UCM_NEEDPASSWORD:
    return -1; // the wide variant above is the only supported path
  case UCM_CHANGEVOLUME:
    return 1; // handled by the wide variant, which runs first
  case UCM_LARGEDICT:
    return 0; // refuse dictionaries above UnRAR's built-in 4 GiB limit
  case UCM_CHANGEVOLUMEW:
  case UCM_PROCESSDATA:
    return goUnrarEvent(c->user, (unsigned int)msg, (void *)p1, (long)p2);
  }
  return 0;
}

void scrub(std::string &s) {
  volatile char *p = (volatile char *)s.data();
  for (size_t i = 0; i < s.size(); i++)
    p[i] = 0;
}

} // namespace

extern "C" {

void *gz_open(const char *path, const char *password, uintptr_t user,
              unsigned int *result, unsigned int *flags) {
  Ctx *c = nullptr;
  try {
    c = new Ctx;
    c->user = user;
    if (password != nullptr) {
      c->has_password = true;
      c->password = password;
    }
    std::vector<wchar_t> wpath = utf8_to_wide(path);
    RAROpenArchiveDataEx rx;
    memset(&rx, 0, sizeof(rx));
    rx.ArcNameW = wpath.data();
    rx.OpenMode = RAR_OM_EXTRACT;
    rx.Callback = callback;
    rx.UserData = (LPARAM)c;
    c->arc = RAROpenArchiveEx(&rx);
    *result = rx.OpenResult;
    *flags = rx.Flags;
    if (c->arc == nullptr) {
      if (*result == 0)
        *result = ERAR_UNKNOWN;
      scrub(c->password);
      delete c;
      return nullptr;
    }
    return c;
  } catch (...) {
    if (c != nullptr) {
      scrub(c->password);
      delete c;
    }
    *result = ERAR_NO_MEMORY;
    return nullptr;
  }
}

int gz_read_header(void *ctx, gz_header *out) {
  Ctx *c = (Ctx *)ctx;
  try {
    c->name.assign(kMaxName, 0);
    c->redir.assign(kMaxName, 0);
    memset(&c->hdr, 0, sizeof(c->hdr));
    c->hdr.FileNameEx = c->name.data();
    c->hdr.FileNameExSize = (unsigned int)c->name.size();
    c->hdr.RedirName = c->redir.data();
    c->hdr.RedirNameSize = (unsigned int)c->redir.size();
    int rc = RARReadHeaderEx(c->arc, &c->hdr);
    if (rc != ERAR_SUCCESS)
      return rc;
    c->name8 = wide_to_utf8(c->name.data());
    c->redir8 = wide_to_utf8(c->redir.data());
    const RARHeaderDataEx &h = c->hdr;
    memset(out, 0, sizeof(*out));
    out->name = c->name8.data();
    out->name_len = c->name8.size();
    out->redir = c->redir8.data();
    out->redir_len = c->redir8.size();
    out->flags = h.Flags;
    out->host_os = h.HostOS;
    out->file_crc = h.FileCRC;
    out->unp_ver = h.UnpVer;
    out->method = h.Method;
    out->file_attr = h.FileAttr;
    out->hash_type = h.HashType;
    out->redir_type = h.RedirType;
    out->dir_target = h.DirTarget;
    out->dict_kb = h.DictSize;
    out->pack_size = ((uint64_t)h.PackSizeHigh << 32) | h.PackSize;
    out->unp_size = ((uint64_t)h.UnpSizeHigh << 32) | h.UnpSize;
    out->mtime_win = ((uint64_t)h.MtimeHigh << 32) | h.MtimeLow;
    memcpy(out->hash, h.Hash, sizeof(out->hash));
    return ERAR_SUCCESS;
  } catch (...) {
    return ERAR_NO_MEMORY;
  }
}

int gz_process(void *ctx, int op) {
  Ctx *c = (Ctx *)ctx;
  try {
    return RARProcessFileW(c->arc, op, nullptr, nullptr);
  } catch (...) {
    return ERAR_UNKNOWN;
  }
}

int gz_close(void *ctx) {
  Ctx *c = (Ctx *)ctx;
  int rc = ERAR_SUCCESS;
  try {
    if (c->arc != nullptr)
      rc = RARCloseArchive(c->arc);
  } catch (...) {
    rc = ERAR_UNKNOWN;
  }
  scrub(c->password);
  delete c;
  return rc;
}

} // extern "C"
