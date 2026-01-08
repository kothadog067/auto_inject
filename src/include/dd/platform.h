#pragma once
#ifndef __USE_POSIX
#define __USE_POSIX
#endif
#include <dd/platform_types.h>
#include <dd/version.h>

#include <limits.h>
#include <stdbool.h>

/**
 * @brief get the kernel name.
 *
 * @return const char*
 */
const char *platform_kernel_name();

/**
 * @brief get the kernel os as a platform_os_type.
 *
 * @return platform_os_type
 */
platform_os_type platform_kernel();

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
 * @brief get the machine architecture as a string.
 *
 * @return const char*
 */
const char *platform_architecture_str();

/**
 * @brief get the machine architecture as a platform_architecture_type.
 *
 * @return platform_architecture_type
 */
platform_architecture_type platform_architecture();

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
 * @brief initialize the platform module
 * @param release_file path to the file containing the os information, if null it will fallback to
 * /etc/os-release
 * @return
 */
bool platform_init(const char *release_file);
