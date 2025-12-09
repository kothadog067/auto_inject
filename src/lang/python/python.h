// need to add copyright header!
#pragma once

#include <dd/languages.h>
#include <dd/version.h>

int python_match();

int python_get_version(semver_t *node_version_out);

int python_get_version_string(char *out, size_t out_max_len);

int python_populate_evaluators();

extern const language_operations python_operations;
