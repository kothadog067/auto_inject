#define _GNU_SOURCE

#include <dd/arena.h>
#include <dd/envs_injector.h>
#include <dd/languages.h>
#include <dd/platform.h>
#include <stdio.h>

#include "../lang/ruby/ruby.h"

#include "test.h"
#include "utils.h"

env_t *ruby_inject_envs(arena_t *arena, const char *package_path);
bool ruby_inject_ignore();

struct lang_ruby {
  char c;
};

UTEST_F_SETUP(lang_ruby) {
  SUPRESS_UNUSED_WARNING();
  platform_init(NULL);
}

UTEST_F_TEARDOWN(lang_ruby) {
    SUPRESS_UNUSED_WARNING();
    set_language(NULL, NULL);
}

UTEST_F(lang_ruby, ruby_language_support) {
    SUPRESS_UNUSED_WARNING();

    uint8_t buffer[65536] = {0};
    arena_t arena = arena_new(buffer, sizeof(buffer));

    // create host_inject.rb file that ruby_inject_envs will look for
    char host_inject_path[PATH_MAX];
    snprintf(host_inject_path, sizeof(host_inject_path), "%s/host_inject.rb", TESTS_TEMP_DIR);
    FILE *host_inject = fopen(host_inject_path, "w");
    ASSERT_NE((intptr_t)host_inject, (intptr_t)NULL);
    fclose(host_inject);

    env_t *envs = ruby_inject_envs(&arena, TESTS_TEMP_DIR);
    ASSERT_EQ(envs_count(envs), (size_t)1);

    char expected_env[PATH_MAX];
    snprintf(expected_env, sizeof(expected_env), "-r%s/host_inject", TESTS_TEMP_DIR);
    ASSERT_STREQ(envs->name, "RUBYOPT");
    ASSERT_STREQ(envs->value, expected_env);

    envs = envs->next;
    ASSERT_EQ(envs, NULL);
    remove(host_inject_path);
}

UTEST_F(lang_ruby, ruby_missing_inject_file) {
    SUPRESS_UNUSED_WARNING();

    uint8_t buffer[65536] = {0};
    arena_t arena = arena_new(buffer, sizeof(buffer));

    env_t *envs = ruby_inject_envs(&arena, TESTS_TEMP_DIR);
    ASSERT_EQ(envs_count(envs), (size_t)0);
}

