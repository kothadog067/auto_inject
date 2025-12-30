#pragma once

#define FOREACH_DD_DLSYM_METHOD(OPERATION)                                                         \
  OPERATION(DD_DLSYM_NONE)                                                                         \
  OPERATION(DD_DLSYM_NOT_FOUND)                                                                    \
  OPERATION(DD_DLSYM_DLSYM)                                                                        \
  OPERATION(DD_DLSYM_LIBC_DLSYM)                                                                   \
  OPERATION(DD_DLSYM_COUNT)

#define GENERATE_ENUM(ENUM) ENUM,
#define GENERATE_STRING(STRING) #STRING,

typedef enum { FOREACH_DD_DLSYM_METHOD(GENERATE_ENUM) } dd_dlsym_method_t;

/**
 * @brief This function tries to find a symbol even when dlsym is not available
 * It will try different methods to resolve a symbol;
 *   1. try to call `dlsym` directly
 *   2. try to call `__libc_dlsym`
 *
 * It will also indicate what method it used which can later be retrieved by
 * `dd_dlsym_method_used` or `dd_dlsym_method_used_name`
 *
 * if a failure to resolve dlsym or __libc_dlsym it will fallback to a dummy wrapper
 * that constantly returns NULL (no_dlsym_proxy)
 *
 * @param name the symbol name to search for
 * @return NULL if not found, pointer to the symbol otherwise
 */
void *dd_dlsym(void *handle, const char *symbol);

/**
 * @brief This function returns the method used to resolve the symbol
 *
 * Prior to using these a call to `dd_dlsym` is required.
 *
 * @return dd_dlsym_method_t the method used
 */
dd_dlsym_method_t dd_dlsym_method_used(void);

/**
 * @brief This function returns the name of the method used to resolve the symbol
 *
 * Prior to using these a call to `dd_dlsym` is required.
 *
 * @return const char* the name of the method used
 */
const char *dd_dlsym_method_used_name(void);
