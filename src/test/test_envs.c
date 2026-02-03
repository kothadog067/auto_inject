#define _GNU_SOURCE

#include "test.h"

#include <dd/envs_injector.h>
#include <dd/inject.h>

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

  struct test_case {
    const char *env_name;
    const char *injected_value;
    const char *existing_value;
    const char *separator;
    bool prepend;
    size_t max_len;
    const char *expected;
  } test_cases[] = {
    {"MERGE_TEST", "injected_value", NULL, ":", ENV_APPEND, 0, "injected_value"},
    {"MERGE_TEST", "injected_value", "existing_value", ":", ENV_APPEND, 0, "existing_value:injected_value"},
    {"MERGE_TEST", "injected_value", "existing_value", " ", ENV_PREPEND, 0, "injected_value existing_value"},
    {"MERGE_TEST", "injected_value", "existing_value:injected_value", ":", ENV_APPEND, 0, "existing_value:injected_value"},
    {"MERGE_TEST", "injected_value", "existing_value", ":", ENV_APPEND, strlen("existing_value")+strlen(":")+strlen("injected_value"), "existing_value:injected_value"},
    {"MERGE_TEST", "injected_value", "existing_value", ":", ENV_APPEND, strlen("existing_value")+strlen(":")+strlen("injected_value") - 1, NULL},
    {"DD_TAGS", "_dd.injection.mode:host", NULL, ",", ENV_PREPEND, 0, "_dd.injection.mode:host"},
    {"DD_TAGS", "_dd.injection.mode:host", "foo:bar,jean:bon", ",", ENV_PREPEND, 0, "_dd.injection.mode:host,foo:bar,jean:bon"},
    {"DD_TAGS", "_dd.injection.mode:host", "foo:bar,_dd.injection.mode:host,jean:bon", ",", ENV_PREPEND, 0, "_dd.injection.mode:host,foo:bar,jean:bon"},
    {"DD_TAGS", "_dd.injection.mode:host", "_dd.injection.mode:host,foo:bar", ",", ENV_PREPEND, 0, "_dd.injection.mode:host,foo:bar"},
  };

  for (size_t i = 0; i < ARRAY_LENGTH(test_cases); i++) {
    struct test_case *test_case = &test_cases[i];

    uint8_t buffer[2048] = {0};
    arena_t arena = arena_new(buffer, sizeof(buffer));

    if (test_case->existing_value) {
      setenv(test_case->env_name, test_case->existing_value, 1);
    }

    env_t *envs = NULL;
    envs = envs_merge(&envs, &arena, test_case->env_name, test_case->injected_value, test_case->separator, test_case->prepend, test_case->max_len);
    if (test_case->expected) {
      ASSERT_STREQ(test_case->env_name, envs->name);
      ASSERT_STREQ(test_case->expected, envs->value);
    } else {
      ASSERT_TRUE(envs == NULL);
    }

    unsetenv(test_case->env_name);
  }
}
