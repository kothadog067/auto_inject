#include "inject.h"

static void __attribute__((constructor)) injection_entrypoint(void)
{
    init_datadog();
}