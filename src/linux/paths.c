#include <fcntl.h>
#include <string.h>
#include <unistd.h>

#include <dd/paths.h>

#define SO_FILENAME "/launcher.preload.so"
#define PROCESS_SUFFIX "/process"
#define MAPS_FILE "/proc/self/maps"

#define PATH_BUF_MAX 4096

static char s_install_path[PATH_BUF_MAX];
static char s_forwarder_path[PATH_BUF_MAX];
static int s_paths_initialized = 0;

// init_paths parses /proc/self/maps to find launcher.preload.so and derives:
//  - s_forwarder_path: the process binary in the same directory as the .so
//  - s_install_path:   the parent directory of the .so's directory
static void init_paths(void) {
  if (s_paths_initialized) {
    return;
  }
  s_paths_initialized = 1;

  int fd = open(MAPS_FILE, O_RDONLY);
  if (fd < 0) {
    return;
  }

  char line[PATH_BUF_MAX];
  size_t line_len = 0;
  char buf[512];
  ssize_t n;
  int found = 0;

  while (!found && (n = read(fd, buf, sizeof(buf))) > 0) {
    for (ssize_t i = 0; i < n && !found; i++) {
      char c = buf[i];
      if (c == '\n') {
        line[line_len] = '\0';

        // The pathname is the only '/'-prefixed field in a maps line.
        char *path_start = (char *)__builtin_memchr(line, '/', line_len);
        if (path_start != NULL) {
          char *so_pos = strstr(path_start, SO_FILENAME);
          if (so_pos != NULL) {
            // dir = path_start .. so_pos (exclusive of the SO filename itself)
            size_t dir_len = (size_t)(so_pos - path_start);

            // s_forwarder_path = dir + "/process"
            if (dir_len + sizeof(PROCESS_SUFFIX) <= PATH_BUF_MAX) {
              memcpy(s_forwarder_path, path_start, dir_len);
              memcpy(s_forwarder_path + dir_len, PROCESS_SUFFIX, sizeof(PROCESS_SUFFIX));
            }

            // s_install_path = parent of dir (last '/' before end of dir)
            char *parent_slash = NULL;
            for (char *p = path_start + dir_len - 1; p >= path_start; p--) {
              if (*p == '/') {
                parent_slash = p;
                break;
              }
            }
            if (parent_slash != NULL) {
              size_t parent_len = (size_t)(parent_slash - path_start);
              if (parent_len < PATH_BUF_MAX) {
                memcpy(s_install_path, path_start, parent_len);
                s_install_path[parent_len] = '\0';
              }
            }

            found = 1;
          }
        }

        line_len = 0;
      } else if (line_len < sizeof(line) - 1) {
        line[line_len++] = c;
      }
    }
  }

  close(fd);
}

const char *install_path(void) {
  init_paths();
  return s_install_path[0] ? s_install_path : NULL;
}

const char *telemetry_forwarder_path(void) {
  init_paths();
  return s_forwarder_path[0] ? s_forwarder_path : NULL;
}
