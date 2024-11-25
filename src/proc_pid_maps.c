#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <linux/limits.h>

#include <dd/proc_pid_maps.h>

#define SELF_MAPS "/proc/self/maps"

// memory_region_t stack = {
//     .low = 0,
//     .high = 0,
//     .name = "[stack]"
// };

// memory_region_t heap = {
//     .low = 0,
//     .high = 0,
//     .name = "[heap]"
// };



int populate_regions_from_self_maps(memory_region_t *region)
{
	size_t stack_start, stack_end;
	char line[256];
	FILE *f;
	int res = 0;

	f = fopen(SELF_MAPS, "r");
	if (!f) {
		return 0;
	}

	while (fgets(line, sizeof(line), f)) {
		res = sscanf(line, "%lx-%lx", &stack_start, &stack_end);
		if (res != 2)
			continue;

        if (strstr(line, region->name)) {
            region->low = stack_start;
            region->high = stack_end - 1;
            return 1;
        }
	}

	fclose(f);
	return 0;
}