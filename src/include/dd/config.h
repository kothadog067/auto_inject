#pragma once

#include <stdbool.h>
#include <dd/config.h>

// Perform the global config initialization.
void config_init();

// get_is_debug returns true when the user has configured debug mode.
bool config_is_debug();

// get_is_enabled returns true when the injector is configured to attempt injection.
bool config_is_enabled();
