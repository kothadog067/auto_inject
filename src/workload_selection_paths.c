#define _GNU_SOURCE

#include <dd/log.h>
#include <dd/strings.h>
#include <dd/workload_selection.h>
#include <limits.h>
#include <stddef.h>

#if defined(_WIN32)
#include <io.h>
#include <windows.h>
#define WLS_PATH_MAX MAX_PATH
#define wls_path_exists(p) (_access((p), 0) == 0)
#else
#include <unistd.h>
#define WLS_PATH_MAX PATH_MAX
#define wls_path_exists(p) (access((p), F_OK) == 0)
#endif

const char *wls_get_rc_orgwide_policies_path(const char *root_path) {
  static char path_buf[WLS_PATH_MAX];

  if (!snprintf_safer(
          path_buf, sizeof(path_buf), "%s/managed/rc-orgwide-wls-policy.bin", root_path
      )) {
    return NULL;
  }

  return path_buf;
}

const char *wls_get_rc_targeted_policies_path(const char *root_path) {
  static char path_buf[WLS_PATH_MAX];

  if (!snprintf_safer(
          path_buf, sizeof(path_buf), "%s/managed/rc-targeted-wls-policy.bin", root_path
      )) {
    return NULL;
  }

  return path_buf;
}

const char *wls_get_user_policies_path(const char *root_path) {
  static char path_buf[WLS_PATH_MAX];

  if (!snprintf_safer(path_buf, sizeof(path_buf), "%s/user-wls-policy.bin", root_path)) {
    return NULL;
  }

  return path_buf;
}
