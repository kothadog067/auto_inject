/** @ingroup modules
 * @file
 * @brief [REFACTOR] The attrs module defines some macros that allow us to
 *     weakly link against certain things. This is useful for language detection
 *     and should be merged into that module.
 */
#pragma once

#define EXTERN_WEAK extern __attribute__((weak))
#define UNUSED __attribute__((unused))
