#pragma once

#define UNUSED(x) (void)(x)
#define EXTERN_WEAK extern __attribute__((weak))
#define OPTION_LEN(opt) {opt, sizeof(opt) - 1, JVM_CMDLINE_NOT_STORED}
#define OPTION_LEN_WITH_ID(opt, id) {opt, sizeof(opt) - 1, id}
