#pragma once

#include <errno.h>
#include <stdbool.h>
#include <string.h>
#include <unistd.h>

#ifndef INSTALL_PATH
#error "INSTALL_PATH is not set."
#endif

#ifndef INJECT_VERSION
#error "INJECT_VERSION is not set."
#endif

#define PROCESS_PATH INSTALL_PATH "/inject/process"
#define INJECT_PROCESS_CMD "inject"

#define DD_FORCE_EXECV_ENVAR "DD_INTERNAL_FORCE_EXECV"

#define ARRAY_LENGTH(a) (sizeof(a) / sizeof(a[0]))

/**
 * @brief result_t represents the result_t of a function.
 * It can be a success or an error. In case of an error, it contains a
 * message describing the error.
 */
typedef struct result_t {
  const char *msg;  // a message describing the error
} result_t;

/**
 * @brief error_from_errno will create an error result_t from the current errno.
 *   if errno == 0 (no error), then is_error() will return false for the
 *   error.
 */
static inline result_t error_from_errno(void) {
  return (result_t){
      .msg = strerror(errno),
  };
}

/**
 * @brief error_msg creates a new error result_t with a message. The message should
 *   be a static string, as error messages are not freed.
 */
static inline result_t error_msg(const char *msg) {
  return (result_t){
      .msg = msg,
  };
}

/**
 * @brief is_error returns whether or not an error occurred. Functions may
 *   return error values, and this function differentiates between normal
 *   function return and actual errors.
 */
static inline bool is_error(result_t err) {
  return err.msg != NULL;
}

/**
 * @brief is_ok returns whether or not an error occurred. Functions may
 *   return error values, and this function differentiates between normal
 *   function return and actual errors.
 */
static inline bool is_ok(result_t err) {
  return err.msg == NULL;
}

/**
 * @brief result_ok is a success result_t value, indicating that no error occurred.
 *  useful for returning successfully from a function which has a result_t return
 *  type.
 */
#define result_ok (result_t){0};
