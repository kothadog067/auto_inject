
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#include <dd/environ.h>

#include "errors.h"

int merge_environ(const char *key, const char *val_a, const char *val_b) {

  size_t new_val_length = val_a ? strlen(val_a) : 0;
  new_val_length += val_b ? strlen(val_b) : 0;
  new_val_length += 2; // a + [space] + b + [null]
  char *new_val = (char *)malloc(new_val_length);
  if (!new_val) {
    return ERROR_MALLOC;
  }

  int res = snprintf(new_val, new_val_length, "%s %s", val_a ? val_a : "",
                     val_b ? val_b : "");
  if (res < 0) {
    return SNPRINTF_ERROR;
  }

  res = setenv(key, new_val, 1);
  if (res) {
    return SETENV_ERROR;
  }

  return SUCCESS;
}

int file_exists(const char *file_path) {
  return access(file_path, F_OK) == 0 ? SUCCESS : ERROR_FILE_DOESNT_EXISTS;
}
