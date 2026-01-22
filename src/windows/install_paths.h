#pragma once

#include <stdbool.h>

#include <windows.h>

/**
 * @brief Initializes the Datadog base path from the DLL path.
 * @param hModule The handle to the DLL module.
 * @return true if the Datadog base path was initialized successfully, false otherwise.
 */
bool datadog_path_init(HMODULE hModule);

/**
 * @brief Gets the Datadog base path from the DLL path.
 * @return The Datadog base path, or NULL if an error occurred.
 */
const char *get_datadog_path(void);
