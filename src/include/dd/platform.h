#pragma once
#define __USE_POSIX
#include <dd/platform_types.h>
#include <dd/version.h>

#include <limits.h>
#include <stdbool.h>

/**
 * @brief get the kernel name.
 *
 * @return const char*
 */
const char *platform_kernel_name(void);

/**
 * @brief get the kernel os as a platform_os_type.
 *
 * @return platform_os_type
 */
platform_os_type platform_kernel(void);

/**
 * @brief get the kernel release.
 *
 * @return const char*
 */
const char *platform_kernel_release(void);

/**
 * @brief get the kernel version.
 *
 * @return const char*
 */
const char *platform_kernel_version(void);

/**
 * @brief get the injection platform.
 *
 * @return platform_injection_types
 */
platform_injection_types config_injection_platform(void);

/**
 * @brief get the libc type.
 *
 * @return platform_libc_flavor
 */
platform_libc_flavor platform_libc(void);

/**
 * @brief get the libc version. e.g. "glibc 2.35" or "musl"
 *
 * @return const char*
 */
const char *platform_libc_version(void);

/**
 * @brief get the libc version as a semver_t.
 *
 * @return semver_t
 */
semver_t platform_libc_version_semver(void);

/**
 * @brief get the machine architecture as a string.
 *
 * @return const char*
 */
const char *platform_architecture_str(void);

/**
 * @brief get the machine architecture as a platform_architecture_type.
 *
 * @return platform_architecture_type
 */
platform_architecture_type platform_architecture(void);

/**
 * @brief get the os name.
 *
 * @return const char*
 */
const char *platform_os_name(void);

/**
 * @brief get the os version.
 *
 * @return const char*
 */
const char *platform_os_version(void);

/**
 * @brief get the machine hostname.
 *
 * @return const char*
 */
const char *platform_hostname(void);

/**
 * @brief initialize the platform module
 * @param release_file path to the file containing the os information, if null it will fallback to
 * /etc/os-release
 * @return
 */
bool platform_init(const char *release_file);
