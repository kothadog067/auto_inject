#define _GNU_SOURCE

#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/un.h>
#include <unistd.h>

#include <dd/log.h>
#include <dd/socket_client.h>
#include <dd/strings.h>

static bool get_socket_path(char *path_buf, size_t path_buf_size) {
  const char *env_path = getenv(TELEMETRY_SOCKET_ENV_VAR);
  if (env_path) {
    return strncpy_safer(path_buf, env_path, path_buf_size);
  }
  return strncpy_safer(path_buf, TELEMETRY_SOCKET_DEFAULT_PATH, path_buf_size);
}

bool socket_client_send(const void *buf, size_t len) {
  char path[sizeof(((struct sockaddr_un *)0)->sun_path)];
  if (!get_socket_path(path, sizeof(path))) {
    DD_LOG_WARNING("telemetry socket path is too long");
    return false;
  }

  int fd = socket(AF_UNIX, SOCK_DGRAM | SOCK_NONBLOCK | SOCK_CLOEXEC, 0);
  if (fd < 0) {
    DD_LOG_DEBUG("failed to create telemetry socket: %s", strerror(errno));
    return false;
  }

  struct sockaddr_un addr = {.sun_family = AF_UNIX};
  strncpy(addr.sun_path, path, sizeof(addr.sun_path) - 1);

  ssize_t sent = sendto(fd, buf, len, 0, (struct sockaddr *)&addr, sizeof(addr));
  close(fd);

  if (sent != (ssize_t)len) {
    DD_LOG_DEBUG("failed to send telemetry datagram: %s", strerror(errno));
    return false;
  }

  return true;
}
