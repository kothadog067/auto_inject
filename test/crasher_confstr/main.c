#define _GNU_SOURCE
#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>

__attribute__((visibility("default")))
size_t confstr(int name, char *buf, size_t len) {
    fprintf(stderr, "BROKEN confstr!!!\n");
    fflush(stderr);

    char *crash = NULL;
    *crash = 42;

    return -1;
}

int main(int argc, char *argv[]) {
  fprintf(stderr, "Hello from crasher_confstr!!\n");

  return 0;
}
