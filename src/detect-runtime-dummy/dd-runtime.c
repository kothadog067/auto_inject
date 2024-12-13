#include <stdio.h>
#include <stdlib.h>
#include <dd/common.h>

void __attribute__((constructor)) dd_init(void) {
    printf("dd_init\n");
    setenv(DD_RUNTIME_INJECTION,"true",1);
}
