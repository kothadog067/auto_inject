// need to add copyright header!
#pragma once

#include <dd/version.h>
#include <dd/languages.h>

int nodejs_match(void);

int nodejs_get_version(semver_t *node_version_out);

int nodejs_get_version_string(char* out, size_t out_max_len);

extern const language_operations nodejs_operations;
