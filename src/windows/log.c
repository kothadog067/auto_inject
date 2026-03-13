#include <dd/log.h>

FILE *log_file_stream = NULL;

bool log_init(void) {
  // File sink is not supported on Windows (paths start with drive letters, not '/')
  return true;
}

bool log_shutdown(void) {
  if (log_file_stream) {
    fflush(log_file_stream);
    fclose(log_file_stream);
    log_file_stream = NULL;
  }
  return true;
}
