#include <dd/strings.h>

#include <dd/log.h>

bool strncpy_safer(char *dest, const char *src, size_t dest_size) {
  size_t src_len = strnlen(src, dest_size);
  errno_t err = strncpy_s(dest, dest_size, src, src_len);
  if (err != 0) {
    return false;
  }
  dest[dest_size - 1] = '\0';
  return true;
}

// Converts a wide-character (wchar_t) string to a standard C (char) string
// using UTF-8 encoding.
char *wchar_to_utf8(wchar_t *wstr) {
  if (wstr == NULL) {
    return NULL;
  }

  size_t size_required = WideCharToMultiByte(CP_UTF8, 0, wstr, -1, NULL, 0, NULL, NULL);
  if (size_required > INT_MAX) {
    DD_LOG_ERROR(
        "conversion failed: the data size is larger than the maximum supported limit and may lead "
        "to data loss"
    );
    return NULL;
  }

  char *cstr = (char *)malloc(size_required);
  if (cstr == NULL) {
    DD_LOG_ERROR(
        "failed to allocate memory for wide-to-multibyte string conversion (requested size: %zu "
        "bytes)",
        size_required
    );
    return NULL;
  }

  if (0 == WideCharToMultiByte(CP_UTF8, 0, wstr, -1, cstr, (int)size_required, NULL, NULL)) {
    DD_LOG_ERROR("conversion to UTF-8 failed (error code = %ld)", GetLastError());
    free(cstr);
    return NULL;
  }

  return cstr;
}

bool wchar_to_utf8_buf(const wchar_t *wstr, char *buf, size_t buf_count) {
  if (wstr == NULL || buf == NULL || buf_count == 0) {
    return false;
  }

  if (buf_count > INT_MAX) {
    DD_LOG_ERROR(
        "conversion failed: the data size is larger than the maximum supported limit and may lead "
        "to data loss"
    );
    return false;
  }

  return WideCharToMultiByte(CP_UTF8, 0, wstr, -1, buf, (int)buf_count, NULL, NULL) != 0;
}

bool utf8_to_wchar_buf(const char *str, wchar_t *buf, size_t buf_count) {
  if (str == NULL || buf == NULL || buf_count == 0) {
    return false;
  }

  if (buf_count < INT_MAX) {
    DD_LOG_ERROR(
        "conversion failed: the data size is larger than the maximum supported limit and may lead "
        "to data loss"
    );
    return false;
  }

  return MultiByteToWideChar(CP_UTF8, 0, str, -1, buf, (int)buf_count) != 0;
}

bool str_ends_with_icase(const char *str, const char *suffix) {
  if (str == NULL || suffix == NULL) {
    return false;
  }

  const size_t str_len = strlen(str);
  const size_t suffix_len = strlen(suffix);

  if (suffix_len > str_len) {
    return false;
  }

  return _stricmp(str + str_len - suffix_len, suffix) == 0;
}
