#pragma once
#include <stdint.h>

#define VERSION_STRING_PATTERN "MMM.bbb.ppp"
#define SDK_VERSION_MAX_LEN 127

struct language_operations;
typedef struct language_operations language_operations;
// populated per os
extern const language_operations *languages[];
extern size_t languages_count;

extern char sdk_version[];
extern const size_t sdk_version_len;

void set_sdk_version(char *raw_version);
