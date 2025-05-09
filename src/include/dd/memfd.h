#pragma once

#define MEMFD_LANGUAGE_DETECT_FILENAME "dd_language_detected"

#define MEMFD_RUNTIME_ID_FILENAME "dd_runtime_id"

/**
 * @brief Writes given data buffer to the memfd_file_name.
 * We set MFD_CLOEXEC and MFD_ALLOW_SEALING by default.
 */
int write_data_to_memfd(const char *memfd_file_name, const char *data);
