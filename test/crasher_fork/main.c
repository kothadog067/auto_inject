#define _GNU_SOURCE
#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>

__attribute__((visibility("default")))
pid_t fork(void) {
    fprintf(stderr, "BROKEN fork!!!\n");
    fflush(stderr);

    char *crash = NULL;
    *crash = 42;

    return -1;
}

int main(int argc, char *argv[]) {
  fprintf(stderr, "Hello from crasher_fork!!\n");

  return 0;
}
