#define _GNU_SOURCE

#pragma once

#include <stdio.h>
#include <stdlib.h>

#include <dd/configuration.h>
#include <dd/languages.h>
#include <dd/processes.h>

#define SET_SINK(sink)                                                                             \
  do {                                                                                             \
    char buffer[12];                                                                               \
    snprintf(buffer, sizeof(buffer), "%d", sink);                                                  \
    setenv(LOG_SINKS_ENV, buffer, 1);                                                              \
  } while (0)

#define SUPRESS_UNUSED_WARNING()                                                                   \
  do {                                                                                             \
    (void)utest_result;  /* suppress unused warning */                                             \
    (void)utest_fixture; /* suppress unused warning */                                             \
  } while (0)

#ifndef TESTS_TEMP_DIR
#define TESTS_TEMP_DIR "../"
#endif

#ifndef TESTS_FIXTURES_DIR
#define TESTS_FIXTURES_DIR "./fixtures/"
#endif

void set_language(const language_operations *language, const char *language_version);
void set_sdk_version(const char *raw_version);
void set_libc(const char *libc_version, bool is_glibc);
void set_process_args(args_t args);
