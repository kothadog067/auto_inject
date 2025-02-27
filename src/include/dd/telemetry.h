#pragma once
#include <stddef.h>
typedef enum {
    TELEMETRY_JSON = 0,
    TELEMETRY_STRING = 1,
} telemetry_type_t;

typedef struct telemetry_config {
  unsigned int timeout_ms;
  char *agent_url;
} telemetry_config_t;

int setup_telemetry(telemetry_config_t *config);

int send_raw_telemetry(const char *data, size_t data_len, telemetry_type_t type);
