#include "test.h"

#include <dd/dd_dlsym.h>

#include "dd/inject.h"
#include "dd/version.h"


void* libc_dlsym_proxy(void *handle, const char *symbol);

// FIXME: our tests are run on Alpine Linux, which doesn't have __libc_dlsym
UTEST(dd_dlsym, libc_dlsym) {
  void *ptr = NULL;

  ptr = NULL;
  ptr = libc_dlsym_proxy(NULL, "sigaction");
  ASSERT_TRUE(ptr == NULL);
}
