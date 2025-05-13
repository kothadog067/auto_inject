#pragma once

/**
 * \section platform environment variables
 *
 */

/**
 * @brief this environment variable is used to identify the platform the injector is running on.
 *
 * currently supported platforms are:
 * - host (#PLATFORM_HOST)
 * - docker (#PLATFORM_DOCKER)
 * - kubernetes (#PLATFORM_K8S)
 *
 */
#define DD_PLATFORM_HOST_ENV "DD_INJECT_SENDER_TYPE"
