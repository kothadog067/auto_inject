
bool strncpy_safer(char *dest, const char *src, size_t dest_size) {
  if (!dest || !src) {
    return false;
  }

  size_t src_len = strnlen(src, dest_size);
  if (src_len + 1 > dest_size) {
    return false;
  }
  strncpy_s(dest, dest_size, src, src_len);
  dest[dest_size - 1] = '\0';

  return true;
}