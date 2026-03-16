#pragma once

// Prevent file descriptor/handle inheritance by child processes.
// Linux: "e" sets O_CLOEXEC (GNU extension)
// Windows: "N" sets O_NOINHERIT (MSVC extension)
#ifdef __linux__
#define FOPEN_CLOEXEC "e"
#elif defined(_WIN32)
#define FOPEN_CLOEXEC "N"
#else
#define FOPEN_CLOEXEC ""
#endif