#pragma once

#include <dd/log.h>
#include <dd/telemetry.h>

typedef struct injector_config {
  telemetry_config_t telemetry_config;
  log_config_t log_config;
} injector_config_t;
