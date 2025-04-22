/** @ingroup modules
 * @file
 * @brief [REFACTOR] proc_pid_maps should be merged into the process module.
 */

#pragma once

#include <stdint.h>
#include <stdlib.h>

typedef struct memory_region {
  uintptr_t low;
  uintptr_t high;
  char name[8];  // max ("[heap]", "[stack]") + 1
} memory_region_t;

int populate_regions_from_self_maps(memory_region_t *region);
