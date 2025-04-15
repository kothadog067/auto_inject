// need to add copyright header!
#define _GNU_SOURCE
#include <stdbool.h>
#include <string.h>

#include <dd/configuration.h>

// str should be null terminated
bool is_falsy(const char *str) {
  return strcasecmp(str, "false") == 0 || strcmp(str, "0") == 0 || strcasecmp(str, "n") == 0;
}
