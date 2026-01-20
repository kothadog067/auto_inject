#pragma once
#include <unistd.h>

/**
 * @brief This function will pass to the callback used in the original dl_iterate_phdr
 * a dl_phdr_info struct that points only to that memory range.
 * 
 * PLEASE USE THE MOCK_DL_ITERATE_PHDR MACRO!
 * 
 * Note: Once done, you should call stop_mock_dl_iterate_phdr() to stock the mocking.
 * 
 * Note: For now we mock this only for the search of patterns in language detection, but if
 * we want a more generic version more work needs to be done (RWX flags, name, etc.)
 * 
 * @param buffer 
 * @param buffer_len 
 */
void start_mock_dl_iterate_phdr(void* buffer, size_t buffer_len);

void stop_mock_dl_iterate_phdr(void);

#define MOCK_DL_ITERATE_PHDR(buffer, buffer_len) for (int _once = (start_mock_dl_iterate_phdr(buffer, buffer_len), 1); _once; _once = (stop_mock_dl_iterate_phdr(), 0))

