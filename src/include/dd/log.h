#pragma once

#include <dd/configuration.h>
#include <dd/log_types.h>
#include <dd/platform.h>
#include <stdbool.h>
#include <time.h>
#include <unistd.h>

#include "../log.h"

/**
 * @brief Log a message to the configured log sinks.
 *
 * @param level The log level.
 * @param fmt The format string.
 * @param ... The format arguments.
 *  * @name Logging Macros
 * @{
 */
#define DD_LOG_ERROR(fmt, ...) __LOG_INTERNAL(LOG_ERR, fmt __VA_OPT__(, ) __VA_ARGS__)
#define DD_LOG_WARNING(fmt, ...) __LOG_INTERNAL(LOG_WARNING, fmt __VA_OPT__(, ) __VA_ARGS__)
#define DD_LOG_INFO(fmt, ...) __LOG_INTERNAL(LOG_INFO, fmt __VA_OPT__(, ) __VA_ARGS__)
#define DD_LOG_DEBUG(fmt, ...) __LOG_INTERNAL(LOG_DEBUG, fmt __VA_OPT__(, ) __VA_ARGS__)
/*
 * @}
 */

/**
 * @brief Initialize the logging system.
 *
 * This function sets up the logging system, including opening syslog if configured.
 *
 * @return true if the initialization was successful, false otherwise.
 */
bool log_init();

/**
 * @brief Shutdown the logging system.
 *
 * This function closes the syslog connection (if used) and performs any necessary cleanup.
 *
 * @return true if the shutdown was successful, false otherwise.
 */
bool log_shutdown();
