#pragma once

#include <errno.h>
#include <stdbool.h>
#include <string.h>

#ifndef _WIN32
#ifndef INSTALL_PATH
#error "INSTALL_PATH is not set."
#endif

#ifndef INJECT_VERSION
#error "INJECT_VERSION is not set."
#endif

#ifndef PROCESS_PATH
#define PROCESS_PATH INSTALL_PATH "/inject/process"
#endif

#define INJECT_PROCESS_CMD "inject"
#define CRASH_RECEIVER_PROCESS_CMD "crash_receiver"
#endif

#define DD_FORCE_EXECV_ENVAR "DD_INTERNAL_FORCE_EXECV"

#define ARRAY_LENGTH(a) (sizeof(a) / sizeof(a[0]))

/**
 * @brief result represents the result of a function.
 * It can be a success or an error. In case of an error, it contains a
 * message describing the error.
 */
typedef struct result {
  const char *msg;  // a message describing the error
} result;

/**
 * @brief error_from_errno will create an error result from the current errno.
 *   if errno == 0 (no error), then is_error() will return false for the
 *   error.
 */
static inline result error_from_errno(void) {
  return (result){
// TODO:bertrand that does not seem great on Windows as it's not thread-safe
#ifdef _WIN32
#pragma warning(push)
#pragma warning(disable : 4996)  // Disable "unsafe/non-standard" warnings
#endif
      .msg = strerror(errno),
#ifdef _WIN32
#pragma warning(pop)
#endif
  };
}

/**
 * @brief error_msg creates a new error result with a message. The message should
 *   be a static string, as error messages are not freed.
 */
static inline result error_msg(const char *msg) {
  return (result){
      .msg = msg,
  };
}

/**
 * @brief is_error returns whether or not an error occurred. Functions may
 *   return error values, and this function differentiates between normal
 *   function return and actual errors.
 */
static inline bool is_error(result err) {
  return err.msg != NULL;
}

/**
 * @brief is_ok returns whether or not an error occurred. Functions may
 *   return error values, and this function differentiates between normal
 *   function return and actual errors.
 */
static inline bool is_ok(result err) {
  return err.msg == NULL;
}

/**
 * @brief result_ok is a success result value, indicating that no error occurred.
 *  useful for returning successfully from a function which has a result return
 *  type.
 */
#define result_ok (result){0};
