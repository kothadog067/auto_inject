#pragma once

#include <dd/telemetry.h>
#include <dd/log.h>

typedef struct injector_config {
    telemetry_config_t telemetry_config;
    log_config_t log_config;
} injector_config_t;
