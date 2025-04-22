/** @ingroup modules
 * @file
 * @brief [REFACTOR] The memfd module is here purely to support the use of an memfd file
 *   which contains metadata about the process. This should likely be merged into the 
 *   process module.
 */

#pragma once

#define MEMFD_LANGUAGE_DETECT_FILENAME "dd_language_detected"

/**
 * @brief Writes given data buffer to the memfd_file_name.
 * We set MFD_CLOEXEC and MFD_ALLOW_SEALING by default.
 */
int write_data_to_memfd(const char *memfd_file_name, const char *data);
