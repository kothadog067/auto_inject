#pragma once

/**
 * @brief records metadata about the current process to memfd.
 *
 * @return void
 */
void record_metadata(const char *language, const char *version);
