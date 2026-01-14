#pragma once

#include <dd/envs_injector.h>

/*
 * @brief Return the path of the Go processor.
 */
const char *go_processor_path(void);

void go_processor_inject(env_t *envs);
