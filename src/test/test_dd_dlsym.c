#include "test.h"

#include <dd/dd_dlsym.h>

#include "dd/inject.h"
#include "dd/version.h"

bool try_dlsym(void **result, const char *name);
bool try_libc_dlsym(void **result, const char *name);
bool try_dl_iterate_phdr(void **result, const char *name);

UTEST(dd_dlsym, dlsym) {
  void *ptr = NULL;
  bool res = false;

  ptr = NULL;
  res = try_dlsym(&ptr, "sigaction");
  ASSERT_TRUE(res);
  ASSERT_TRUE(ptr != NULL);

  ptr = NULL;
  res = try_dlsym(&ptr, "sigaction_not_found");
  ASSERT_TRUE(res);
  ASSERT_TRUE(ptr == NULL);
}

// FIXME: our tests are run on Alpine Linux, which doesn't have __libc_dlsym
UTEST(dd_dlsym, libc_dlsym) {
  void *ptr = NULL;
  bool res = false;

  ptr = NULL;
  res = try_libc_dlsym(&ptr, "sigaction");
  ASSERT_FALSE(res);
  ASSERT_TRUE(ptr == NULL);
}

UTEST(dd_dlsym, dl_iterate_phdr) {
  void *ptr = NULL;
  bool res = false;

  ptr = NULL;
  res = try_dl_iterate_phdr(&ptr, "sigaction");
  ASSERT_TRUE(res);
  ASSERT_TRUE(ptr != NULL);

  ptr = NULL;
  res = try_dl_iterate_phdr(&ptr, "sigaction_not_found");
  ASSERT_TRUE(res);
  ASSERT_TRUE(ptr == NULL);
}
