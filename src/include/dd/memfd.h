#pragma once

#define MEMFD_LANGUAGE_DETECT_FILENAME "dd_language_detected"

#define MEMFD_METADATA_FILENAME "dd_inject_info"

/**
 * @brief records metadata about the current process to memfd.
 *
 * @return void
 */
void record_memfd_info();
