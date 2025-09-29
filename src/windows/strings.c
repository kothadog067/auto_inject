#include <dd/strings.h>

bool strncpy_safer(char *dest, const char *src, size_t dest_size) {
  size_t src_len = strnlen(src, dest_size);
  errno_t err = strncpy_s(dest, dest_size, src, src_len);
  if (err != 0) {
    return false;
  }
  dest[dest_size - 1] = '\0';
  return true;
}
