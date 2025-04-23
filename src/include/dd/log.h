#pragma once

#include <dd/configuration.h>
#include <dd/log_types.h>
#include <dd/platform.h>
#include <stdbool.h>
#include <time.h>
#include <unistd.h>

#include "../log.h"

/**
 * @brief Initialize the log system.
 * This will get configuration from the config module as opposed to using the default values.
 *
 * @return true
 * @return false
 */
bool log_init();

/**
 * @brief Terminate the log system.
 * This will close any open log files or connections.
 *
 * @return true
 * @return false
 */
bool log_close();

/**
 * @brief Log a message to the configured log sinks.
 *
 * @param level The log level.
 * @param fmt The format string.
 * @param ... The format arguments.
 *  * @name Logging Macros
 * @{
 */
#define DD_LOG_ERROR(fmt, ...) __LOG_INTERNAL(LOG_ERR, fmt, ##__VA_ARGS__)
#define DD_LOG_WARNING(fmt, ...) __LOG_INTERNAL(LOG_WARNING, fmt, ##__VA_ARGS__)
#define DD_LOG_INFO(fmt, ...) __LOG_INTERNAL(LOG_INFO, fmt, ##__VA_ARGS__)
#define DD_LOG_DEBUG(fmt, ...) __LOG_INTERNAL(LOG_DEBUG, fmt, ##__VA_ARGS__)
/*
 * @}
 */
