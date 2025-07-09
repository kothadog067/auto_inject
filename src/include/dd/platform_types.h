#pragma once

/**
 * @brief defines an enum value for the different supported libc flavors.
 *
 * TODO: add support for other libc flavors (uclibc, dietlibc, bionic, etc.)
 * currently supported libc flavors are:
 * - GNU libc (LIBC_GLIBC)
 * - musl (LIBC_MUSL)
 * - Darwin libc (LIBC_DARWIN)
 *
 */
typedef enum { LIBC_GLIBC, LIBC_MUSL, LIBC_DARWIN } platform_libc_flavor;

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
