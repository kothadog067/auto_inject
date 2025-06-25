#pragma once
#define __USE_POSIX
#include <dd/platform_types.h>
#include <dd/version.h>

#include <limits.h>
#include <stdbool.h>
#include <stdint.h>
#include <unistd.h>

/**
 * @brief get the kernel name.
 *
 * @return const char*
 */
const char *platform_kernel_name();

/**
 * @brief get the kernel release.
 *
 * @return const char*
 */
const char *platform_kernel_release();

/**
 * @brief get the kernel version.
 *
 * @return const char*
 */
const char *platform_kernel_version();

/**
 * @brief get the injection platform.
 *
 * @return platform_injection_types
 */
platform_injection_types config_injection_platform();

/**
 * @brief get the libc type.
 *
 * @return platform_libc_flavor
 */
platform_libc_flavor platform_libc();

/**
 * @brief get the libc version. e.g. "glibc 2.35" or "musl"
 *
 * @return const char*
 */
const char *platform_libc_version();

/**
 * @brief get the libc version as a semver_t.
 *
 * @return semver_t
 */
semver_t platform_libc_version_semver();

/**
 * @brief get the machine architecture.
 *
 * @return const char*
 */
const char *platform_architecture();

/**
 * @brief get the os name.
 *
 * @return const char*
 */
const char *platform_os_name();

/**
 * @brief get the os version.
 *
 * @return const char*
 */
const char *platform_os_version();

/**
 * @brief get the machine hostname.
 *
 * @return const char*
 */
const char *platform_hostname();

/**
 * @brief get the command line of the current process.
 *
 * @return const char*
 */
const char *platform_command_line();

/**
 * @brief get the process creation time in milliseconds since epoch.
 *
 * @return int64_t
 */
int64_t platform_create_time_millis();

/**
 * @brief initialize the platform module.
 *
 * @return true
 * @return false
 */
bool platform_init();
