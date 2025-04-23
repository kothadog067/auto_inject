#pragma once

#include <errno.h>
#include <stdbool.h>
#include <string.h>
#include <unistd.h>

#define ARRAY_LENGTH(a) (sizeof(a) / sizeof(a[0]))

#define debug_print_pre(...)                                                                       \
  { debug_print("[datadog_preload_hook][%d] ", getpid()); }

#define debug_print(...)                                                                           \
  {                                                                                                \
    if (config_is_debug()) {                                                                       \
      fprintf(stderr, __VA_ARGS__);                                                                \
    }                                                                                              \
  }

#define debug_println(...)                                                                         \
  {                                                                                                \
    debug_print_pre();                                                                             \
    debug_print(__VA_ARGS__);                                                                      \
    debug_print("\n");                                                                             \
  }

/**
 * @brief error represents a potential error. Not all values of type error
 *   are errors, so that functions with an error return type can return
 *   a non-error value.
 */
typedef struct error {
  const char *msg;  // a message describing the error
} error;

/**
 * @brief error_from_errno will create an error from the current errro.
 *   if errno == 0 (no error), then is_error() will return false for the
 *   error.
 */
static inline error error_from_errno(void) {
  return (error){
      .msg = strerror(errno),
  };
}

/**
 * @brief error_msg creates a new error with a message. The message should
 *   be a static string, as error messages are not freed.
 */
static inline error error_msg(const char *msg) {
  return (error){
      .msg = msg,
  };
}

/**
 * @brief is_error returns whether or not an error occurred. Functions may
 *   return error values, and this function differentiates between normal
 *   function return and actual errors.
 */
static inline bool is_error(error err) {
  return err.msg != NULL;
}

/**
 * @brief error_ok is an "ok" error value, indicating that no error occurred.
 *  useful for returning successfully from a function which has an error return
 *  type.
 */
#define error_ok (error){0};
