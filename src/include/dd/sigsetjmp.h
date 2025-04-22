/** @ingroup modules
 * @file
 * @brief [REFACTOR] It's not totally clear where this belongs, but it is not a module.
 *  It is a workaround for a difference between glibc and musl.
 *  See: https://stackoverflow.com/a/15310563/29147358
 */
#pragma once

// workaround for glibc missing sigsetjmp but musl does
// https://stackoverflow.com/a/15310563/29147358
#include <setjmp.h>
#ifdef __cplusplus
extern "C" {
void siglongjmp(jmp_buf env, int val);
int sigsetjmp(jmp_buf env, int savemask);
}
#endif
void siglongjmp(jmp_buf env, int val) {
  longjmp(env, val);
}
int sigsetjmp(jmp_buf env, int savemask) {
  (void)savemask;
  return setjmp(env);
}
