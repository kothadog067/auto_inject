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
      .msg = strerror(errno),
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

/**
 * @brief Represents the result of an injection attempt.
 */
typedef enum {
  INJECT_RESULT_SUCCESS,
  INJECT_RESULT_SKIPPED,
  INJECT_RESULT_ERROR,
  INJECT_RESULT_UNKNOWN,
} inject_result_t;

/**
 * @brief Classifies the result of an injection attempt.
 */
typedef enum {
  INJECT_RESULT_CLASS_SYSTEM_ERROR,
  INJECT_RESULT_CLASS_SUCCESS,
  INJECTION_RESULT_CLASS_UNKNOWN,
} inject_result_class_t;

/**
 * @brief Returns the result of an injection attempt.
 *
 * @return inject_result_t The result of the injection.
 */
inject_result_t inject_result();

/**
 * @brief Sets the result of an injection attempt.
 *
 * @param result The result of the injection to set.
 * @param result_class The class of the injection result.
 * @param format A format string for the reason message.
 * @param ... Additional arguments for the format string.
 */
void inject_result_set(
    inject_result_t inject_result,
    inject_result_class_t result_class,
    const char *format,
    ...
) __attribute__((format(printf, 3, 4)));

/**
 * @brief Returns the class of the result of an injection attempt.
 *
 * @return inject_result_class_t The class of the injection result.
 */
inject_result_class_t inject_result_class();

/**
 * @brief Returns the reason for the result of an injection attempt. This is a human readable string
 * that we will display to the end user.
 *
 * @return const char* The reason for the injection result.
 */
const char *inject_result_reason();