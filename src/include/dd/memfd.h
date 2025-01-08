#pragma once

/**
 * @brief Writes given data buffer to the memfd_file_name.
 * We set MFD_CLOEXEC and MFD_ALLOW_SEALING by default.
 */
int write_data_to_memfd(const char *memfd_file_name, const char *data);
