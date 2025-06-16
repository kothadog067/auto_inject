#pragma once

#ifndef __APPLE__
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
#endif
