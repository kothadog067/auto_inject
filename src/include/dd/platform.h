#pragma once
#define __USE_POSIX
#include <limits.h>
#include <unistd.h>
#include <stdbool.h>

/**
 * @brief get the machine hostname.
 * 
 * @return const char* 
 */
const char* platform_hostname();

/**
 * @brief initialize the platform module.
 * 
 * @return true 
 * @return false 
 */
bool platform_init();
