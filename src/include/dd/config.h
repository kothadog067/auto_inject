#pragma once

#include <stdbool.h>

typedef struct config {
  bool is_debug; // true when the user has configured debug mode
  bool is_enabled;
} config; 

extern config cfg;

// Perform the global config initialization.
void config_init();

