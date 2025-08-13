#pragma once

#include <dd/policies/error_codes.h>

#include <fcntl.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <sys/mman.h>
#include <sys/stat.h>

typedef enum policy_buffer_type {
  POLICY_HARDCODED,
  POLICY_REMOTE,
  POLICY_USER,
} policy_buffer_type;

typedef struct policy_buffer {
  const char *filename;           // name of the file containing the policy
  const uint8_t *data;            // pointer to the policy data
  size_t size;                    // size of the policy data
  const policy_buffer_type type;  // type of the policy (hardcoded, remote, user)
  const bool optional;            // whether the policy is optional or not
  const bool munmap;              // whether the policy data should be unmapped after use
  plcs_errors error;              // error code if any
} policy_buffer;

/**
 * @brief Unmap (munmap) the policy files.
 *
 * @param policies
 * @param count
 */
void unmap_policies(policy_buffer *policies[], size_t count);

/**
 * @brief Memory-map (mmap) the policy files.
 *
 * @param policies
 * @param count
 */
void mmap_policies(policy_buffer *policies[], size_t count);
