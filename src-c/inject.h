#pragma once

#include <stddef.h>

// buf_t contains a char* which is valid over the associated length
// The data can be either owned, in which case i needs to be free-d after use
// or a slice of another buffer.
typedef struct buf_t
{
    char *data;
    size_t len;
} buf_t;

void init_datadog(void);
