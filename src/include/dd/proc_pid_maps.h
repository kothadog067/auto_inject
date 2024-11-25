#pragma once

#include <stdint.h>
#include <stdlib.h>

typedef struct memory_region {
    uintptr_t low;
    uintptr_t high;
    char name[8];  // max ("[heap]", "[stack]") + 1
} memory_region_t;


extern int populate_regions_from_self_maps(memory_region_t *region);
