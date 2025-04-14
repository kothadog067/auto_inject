#pragma once

#include <stdbool.h>
#include <unistd.h>

#define ARRAY_LENGTH(a) (sizeof(a) / sizeof(a[0]))

void debug_print_pre(void);

__attribute__((format(printf, 1, 2))) void debug_print(const char *format, ...);

__attribute__((format(printf, 1, 2))) void debug_println(const char *format, ...);


typedef struct error {
  const char *error;
} error;

error error_from_errno(void);
error error_msg(const char*);
bool is_error(error);
#define error_ok (error){0};

