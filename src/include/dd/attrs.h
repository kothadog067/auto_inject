#pragma once

#define EXTERN_WEAK extern __attribute__((weak))
#define UNUSED __attribute__((unused))

#if defined(TESTS)
#define STATIC_UNLESS_TESTS
#else
#define STATIC_UNLESS_TESTS static
#endif
