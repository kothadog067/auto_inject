#include "test.h"

#include <sys/random.h>

#include <dd/uuid.h>

#include "dd/inject.h"

ssize_t _getrandom(uint8_t *buf, size_t buflen, unsigned int flags);
ssize_t _urandom(uint8_t *buf, size_t buflen);

UTEST(uuid, generate_uuid) {
  char uuid1[37] = {0};
  ASSERT_TRUE(generate_uuid(uuid1));
  char uuid2[37] = {0};
  ASSERT_TRUE(generate_uuid(uuid2));
  char uuid3[37] = {0};
  ASSERT_TRUE(generate_uuid(uuid3));

  ASSERT_STRNE(uuid1, uuid2);
  ASSERT_STRNE(uuid1, uuid3);
  ASSERT_STRNE(uuid2, uuid3);

  ASSERT_TRUE(strlen(uuid1) == 36);
  ASSERT_TRUE(uuid1[14] == '4'); // version 4
  ASSERT_TRUE(uuid1[19] == '8' || uuid1[19] == '9' ||
    uuid1[19] == 'a' || uuid1[19] == 'b'); // variant RFC 4122

  ASSERT_TRUE(uuid1[8] == '-');
  ASSERT_TRUE(uuid1[13] == '-');
  ASSERT_TRUE(uuid1[18] == '-');
  ASSERT_TRUE(uuid1[23] == '-');
  ASSERT_TRUE(uuid1[36] == '\0');
}

static bool assert_random_bytes(uint8_t *buf, size_t buflen) {
  bool all_zero = true;
  for (size_t i = 0; i < buflen; i++) {
    if (buf[i] != 0) {
      all_zero = false;
      break;
    }
  }
  return !all_zero;
}

UTEST(uuid, _getrandom) {
  uint8_t buf[16] = {0};
  ssize_t ret = _getrandom(buf, sizeof(buf), GRND_NONBLOCK);

  ASSERT_EQ(ret, (ssize_t)sizeof(buf));
  ASSERT_TRUE(assert_random_bytes(buf, sizeof(buf)));
}

UTEST(uuid, _urandom) {
  uint8_t buf[16] = {0};
  ssize_t ret = _urandom(buf, sizeof(buf));

  ASSERT_EQ(ret, (ssize_t)sizeof(buf));
  ASSERT_TRUE(assert_random_bytes(buf, sizeof(buf)));
}
