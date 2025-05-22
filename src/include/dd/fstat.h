#pragma once

#include <sys/stat.h>
#include <sys/statfs.h>
#ifdef __cplusplus
extern "C" {
int fstat(int fd, struct stat *buf);
int sigsetjmp(jmp_buf env, int savemask);
}
#else
#endif

int fstat(int fd, struct stat *buf) {
    return fstatfs(fd, (struct statfs *)buf);
}
