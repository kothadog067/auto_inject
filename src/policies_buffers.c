#include "policies_buffers.h"
#include <dd/log.h>

#include <errno.h>
#include <string.h>

static inline bool is_mappable(const policy_buffer *policy) {
  return policy && policy->munmap && policy->filename;
}

bool mmap_policy(policy_buffer *policy) {
  if (!is_mappable(policy)) {
    DD_LOG_DEBUG("Policy %s is not mappable, skipping mmap", policy->filename);
    return true;  // no need to mmap if not mappable
  }
  int fd = open(policy->filename, O_RDONLY);
  struct stat sb;
  fstat(fd, &sb);

  policy->data = (const uint8_t *)mmap(NULL, (size_t)sb.st_size, PROT_READ, MAP_PRIVATE, fd, 0);
  if (policy->data == MAP_FAILED) {
    DD_LOG_WARNING("Failed to mmap policies file %s: %s", policy->filename, strerror(errno));
    return false;
  }
  DD_LOG_DEBUG("Policy %s mmaped successfully", policy->filename);

  policy->size = (size_t)sb.st_size;

  return true;
}

void mmap_policies(policy_buffer *policies[], size_t count) {
  for (size_t i = 0; i < count; i++) {
    if (mmap_policy(policies[i])) {
      DD_LOG_DEBUG("Policy %s mmaped successfully", policies[i]->filename);
      continue;
    }
    DD_LOG_ERROR("Failed to mmap policy %s", policies[i]->filename);
  }
}

static inline bool unmap_policy(policy_buffer *policy) {
  if (!is_mappable(policy)) {
    DD_LOG_DEBUG("Policy %s is not mappable, skipping unmap", policy->filename);
    return true;  // no need to unmap if not mappable
  }
  if (munmap((void *)policy->data, policy->size) == -1) {
    DD_LOG_ERROR("Failed to unmap policy %s: %s", policy->filename, strerror(errno));
    return false;
  }

  DD_LOG_DEBUG("Policy %s unmapped successfully", policy->filename);

  policy->data = NULL;  // reset pointer after unmapping
  policy->size = 0;     // reset size after unmapping

  return true;
}

void unmap_policies(policy_buffer *policies[], size_t count) {
  for (size_t i = 0; i < count; i++) {
    if (unmap_policy(policies[i])) {
      DD_LOG_DEBUG("Policy %s unmapped successfully", policies[i]->filename);
      continue;
    }
    DD_LOG_ERROR("Failed to unmap policy %s", policies[i]->filename);
  }
}
