#pragma once

typedef enum {
  DD_DLSYM_NONE = 0,
  DD_DLSYM_DLSYM,
  DD_DLSYM_LIBC_DLSYM,
} dd_dlsym_method_t;

/**
 * @brief This function tries to find a symbol even when dlsym is not available
 * It will try different methods to resolve a symbol;
 *   1. try to call `dlsym` directly
 *   2. try to call `__libc_dlsym`
 *
 * It will also indicate what method it used which can later be retrieved by
 * `dd_dlsym_method_used` or `dd_dlsym_method_used_name`
 *
 * @param name the symbol name to search for
 * @return NULL if not found, pointer to the symbol otherwise
 */
void *dd_dlsym(const char *name);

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
