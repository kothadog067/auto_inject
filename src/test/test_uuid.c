#include "test.h"

#include <dd/inject.h>
#include <dd/uuid.h>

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
  ASSERT_TRUE(uuid1[14] == '4');  // version 4
  ASSERT_TRUE(
      uuid1[19] == '8' || uuid1[19] == '9' || uuid1[19] == 'a' || uuid1[19] == 'b'
  );  // variant RFC 4122

  ASSERT_TRUE(uuid1[8] == '-');
  ASSERT_TRUE(uuid1[13] == '-');
  ASSERT_TRUE(uuid1[18] == '-');
  ASSERT_TRUE(uuid1[23] == '-');
  ASSERT_TRUE(uuid1[36] == '\0');
}
