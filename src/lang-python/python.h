// need to add copyright header!
#pragma once

#include <dd/version.h>
#include <dd/languages.h>

int python_match(void);

int python_get_version(semver_t *node_version_out);

int python_get_version_string(char* out, size_t out_max_len);

int Py_GetVersion_to_semver_t(semver_t *python_version_out);

extern const language_operations python_operations;
