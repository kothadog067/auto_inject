#pragma once

/**
 * @brief defines an enum value for the different supported libc flavors.
 *
 * TODO: add support for other libc flavors (uclibc, dietlibc, bionic, etc.)
 * currently supported libc flavors are:
 * - GNU libc (LIBC_GLIBC)
 * - musl (LIBC_MUSL)
 *
 */
#define LIBC_LIST                                                                                  \
  X(LIBC_GLIBC, "glibc")                                                                           \
  X(LIBC_MUSL, "musl")

// Generate enum
typedef enum {
#define X(name, str) name,
  LIBC_LIST
#undef X
      LIBC_COUNT
} platform_libc_flavor;

extern const char *platform_libc_flavor_str[];

/**
 * @brief defines an enum value for the different supported architectures.
 *
 * currently supported architectures are:
 * - x86_64 (ARCH_X86_64)
 * - aarch64 (ARCH_AARCH64)
 * - unknown (ARCH_UNKNOWN)
 */
typedef enum { ARCH_X86_64, ARCH_AARCH64, ARCH_UNKNOWN } platform_architecture_type;

/**
 * @brief defines an enum value for the different supported operating systems.
 *
 * currently supported operating systems are:
 * - linux (PLATFORM_LINUX)
 */
typedef enum { PLATFORM_LINUX, PLATFORM_UNKNOWN } platform_os_type;

/**
 * @brief defines an enum value for the different supported injection platforms.
 *
 * currently supported platforms are:
 * - host (#PLATFORM_HOST)
 * - docker (P#LATFORM_DOCKER)
 * - kubernetes (#PLATFORM_K8S)
 *
 */
typedef enum { PLATFORM_HOST, PLATFORM_DOCKER, PLATFORM_K8S } platform_injection_types;

#define PLATFORM_DEFAULT PLATFORM_HOST

#define HOST_STR "host"
#define DOCKER_STR "docker"
#define K8S_STR "k8s"
#define DEFAULT_STR HOST_STR

#define PLATFORM_HOST_STR "platform:" HOST_STR
#define PLATFORM_DOCKER_STR "platform:" DOCKER_STR
#define PLATFORM_K8S_STR "platform:" K8S_STR
