#pragma once

#include <dd/languages.h>

int jvm_match(void);

int jvm_get_version(semver_t *jvm_version_out);

int jvm_get_version_string(char *out, size_t out_max_len);

extern const language_operations jvm_operations;
