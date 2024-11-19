// need to add copyright header!
#pragma once

#include <dd/version.h>

int nodejs_match(void);

int nodejs_get_version(semver_t *node_version_out);

int nodejs_get_version_string(char* out, size_t out_max_len);
