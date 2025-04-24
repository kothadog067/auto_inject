#pragma once

#include <stdbool.h>

// config_init performs the global config initialization.
void config_init(void);

// config_is_debug returns true when the user has configured debug mode.
bool config_is_debug(void);

// config_is_enabled returns true when the injector is configured to attempt injection.
bool config_is_enabled(void);

// config_telemetry_is_enabled() returns true when the injector should emit telemetry.
bool config_telemetry_is_enabled(void);
