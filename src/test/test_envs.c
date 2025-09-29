#define _GNU_SOURCE

#include "test.h"

#include <dd/envs_injector.h>

UTEST(envs, add) {
  uint8_t buffer[2048] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  env_t *envs = NULL;

  envs = envs_add(&envs, &arena, "DD_TEST", "test");
  ASSERT_EQ(envs_count(envs), (size_t)1);
  ASSERT_STREQ(envs->name, "DD_TEST");
  ASSERT_STREQ(envs->value, "test");

  envs = envs_add(&envs, &arena, "DD_TEST2", "test2");
  ASSERT_EQ(envs_count(envs), (size_t)2);
  ASSERT_STREQ(envs->name, "DD_TEST2");
  ASSERT_STREQ(envs->value, "test2");

  ASSERT_STREQ(envs->next->name, "DD_TEST");
  ASSERT_STREQ(envs->next->value, "test");
}

UTEST(envs, merge) {
  uint8_t buffer[2048] = {0};
  arena_t arena = arena_new(buffer, sizeof(buffer));

  env_t *envs = NULL;

  envs = envs_merge(&envs, &arena, "MERGE_TEST", "injected_value", ":", ENV_APPEND, 0);
  ASSERT_STREQ(envs->name, "MERGE_TEST");
  ASSERT_STREQ(envs->value, "injected_value");

  setenv("MERGE_TEST", "existing_value", 1);
  envs = envs_merge(&envs, &arena, "MERGE_TEST", "injected_value", ":", ENV_APPEND, 0);
  ASSERT_STREQ(envs->name, "MERGE_TEST");
  ASSERT_STREQ(envs->value, "existing_value:injected_value");

  setenv("MERGE_TEST", "existing_value", 1);
  envs = envs_merge(&envs, &arena, "MERGE_TEST", "injected_value", " ", ENV_PREPEND, 0);
  ASSERT_STREQ(envs->name, "MERGE_TEST");
  ASSERT_STREQ(envs->value, "injected_value existing_value");

  setenv("MERGE_TEST", "existing_value:injected_value", 1);
  envs = envs_merge(&envs, &arena, "MERGE_TEST", "injected_value", ":", ENV_APPEND, 0);
  ASSERT_STREQ(envs->name, "MERGE_TEST");
  ASSERT_STREQ(envs->value, "existing_value:injected_value");

  setenv("MERGE_TEST", "existing_value", 1);
  envs = envs_merge(&envs, &arena, "MERGE_TEST", "injected_value", ":", ENV_APPEND, strlen("existing_value")+strlen(":")+strlen("injected_value"));
  ASSERT_STREQ(envs->name, "MERGE_TEST");
  ASSERT_STREQ(envs->value, "existing_value:injected_value");

  setenv("MERGE_TEST", "existing_value", 1);
  envs = envs_merge(&envs, &arena, "MERGE_TEST", "injected_value", ":", ENV_APPEND, strlen("existing_value")+strlen(":")+strlen("injected_value") - 1);
  ASSERT_TRUE(envs == NULL);
}
