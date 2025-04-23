#define _GNU_SOURCE

#pragma once

#include <dd/configuration.h>
#include <stdio.h>
#include <stdlib.h>

#define SET_SINK(sink)                                                                             \
  do {                                                                                             \
    char buffer[12];                                                                               \
    snprintf(buffer, sizeof(buffer), "%d", sink);                                                  \
    setenv(LOG_SINKS_ENV, buffer, 1);                                                              \
  } while (0)

#define SET_LOG_LEVEL(level)                                                                       \
  do {                                                                                             \
    setenv(LOG_LEVEL_ENV, log_levelo_string(level), 1);                                            \
  } while (0)
