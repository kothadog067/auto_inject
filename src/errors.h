#pragma once

#include "lang-nodejs/errors.h"

#define ERROR_CODES                                                            \
  X(MATCH_SUCCESS, "Language was matched succesfully")                         \
  X(MATCH_ERROR, "Language could not be matched")                              \
  X(SUCCESS, "")                                                               \
  X(ERROR_MALLOC, "malloc() failed")                                           \
  X(ERROR_FILE_DOESNT_EXISTS, "the file could not be found")                   \
  X(SNPRINTF_ERROR, "snprintf encoutered an encoding error")                   \
  X(SETENV_ERROR, "setenv() return an error")                                  \
  NODE_JS_ERROR_CODES

typedef enum error_codes {
#define X(name, str) name,
  ERROR_CODES
#undef X
} error_codes;

static const char *error_strings[] = {
#define X(name, str) [name] = str,
    ERROR_CODES
#undef X
};

static inline const char *get_error_string(error_codes code) {
  return error_strings[code];
}
