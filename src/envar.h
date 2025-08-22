#pragma once

#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#ifndef _WIN32
#include <strings.h>
#endif

/**
 * @brief Reads a boolean value from an environment variable and assigns it to `var`.
 * If the variable is not set or contains an invalid value, assigns the fallback.
 *
 * @param var         The variable to assign the result to (int or _Bool).
 * @param envar       The name of the environment variable (string).
 * @param default_val The fallback value to use if the env var is missing or invalid.
 *
 * This is a small superset of values accepted by Go's strconv.ParseBool, which we use
 * in many places.
 * Accepted true values: "1", "t", "true", "y"   (case-insensitive)
 * Accepted false values: "0", "f", "false", "n" (case-insensitive)
 */
#define GET_ENVAR_BOOL_OR_DEFAULT(var, envar, default_val)                                         \
  do {                                                                                             \
    const char *_env = getenv(envar);                                                              \
    if (_env) {                                                                                    \
      if (strcasecmp(_env, "1") == 0 || strcasecmp(_env, "t") == 0 ||                              \
          strcasecmp(_env, "true") == 0 || strcasecmp(_env, "y") == 0) {                           \
        (var) = 1;                                                                                 \
      } else if (strcasecmp(_env, "0") == 0 || strcasecmp(_env, "f") == 0 ||                       \
                 strcasecmp(_env, "false") == 0 || strcasecmp(_env, "n") == 0) {                   \
        (var) = 0;                                                                                 \
      } else {                                                                                     \
        (var) = (default_val);                                                                     \
      }                                                                                            \
    } else {                                                                                       \
      (var) = (default_val);                                                                       \
    }                                                                                              \
  } while (0)

/**
 * @brief Reads a boolean value from an environment variable and assigns it to `var`.
 * If the environment variable is not set, keeps the original value of var.
 *
 * @param var         The variable to assign the result to (int or _Bool).
 * @param envar       The name of the environment variable.
 */
#define GET_ENVAR_BOOL(var, envar) GET_ENVAR_BOOL_OR_DEFAULT(var, envar, var)

/**
 * @brief Reads a string from an environment variable and assigns it to `var`.
 * If the variable is not set, assigns the provided default string.
 *
 * @param var         The variable to assign the result to (const char*).
 * @param envar       The name of the environment variable.
 * @param default_val The fallback string if the environment variable is not set.
 */
#define GET_ENVAR_STRING_OR_DEFAULT(var, envar, default_val)                                       \
  do {                                                                                             \
    const char *_env = getenv(envar);                                                              \
    (var) = (_env != NULL ? _env : (default_val));                                                 \
  } while (0)

/**
 * @brief Reads a string from an environment variable and assigns it to `var`.
 * If the environment variable is not set, keeps the original value of var.
 *
 * @param var         The variable to assign the result to (const char*).
 * @param envar       The name of the environment variable.
 */
#define GET_ENVAR_STRING(var, envar) GET_ENVAR_STRING_OR_DEFAULT(var, envar, var)

/**
 * @brief Reads an unsigned integer from an environment variable and assigns it to `var`.
 * If the variable is not set, non-numeric, or out of range, assigns the default.
 *
 * @param var         The variable to assign the result to (unsigned int).
 * @param envar       The name of the environment variable.
 * @param default_val The fallback value if the env var is invalid or missing.
 */
#define GET_ENVAR_UINT_OR_DEFAULT(var, envar, default_val)                                         \
  do {                                                                                             \
    const char *_env = getenv(envar);                                                              \
    if (_env) {                                                                                    \
      char *_endptr = NULL;                                                                        \
      errno = 0;                                                                                   \
      unsigned long _val = strtoul(_env, &_endptr, 10);                                            \
      if (errno == 0 && _endptr != _env && *_endptr == '\0') {                                     \
        (var) = (unsigned int)_val;                                                                \
      } else {                                                                                     \
        (var) = (default_val);                                                                     \
      }                                                                                            \
    } else {                                                                                       \
      (var) = (default_val);                                                                       \
    }                                                                                              \
  } while (0)

/**
 * @brief Reads an unsigned integer from an environment variable and assigns it to `var`.
 * If the environment variable is not set, keeps the original value of var.
 *
 * @param var         The variable to assign the result to (unsigned int).
 * @param envar       The name of the environment variable.
 */
#define GET_ENVAR_UINT(var, envar) GET_ENVAR_UINT_OR_DEFAULT(var, envar, var)
