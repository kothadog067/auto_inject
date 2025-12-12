#pragma once

#ifdef _WIN32

#include <process.h>
#include "win_syslog_compat.h"

#define strncasecmp _strnicmp
#define strcasecmp _stricmp
#define getpid _getpid

#include <BaseTsd.h>
typedef SSIZE_T ssize_t;  // Windows does not define ssize_t

#elif defined(__linux__)

#include <sys/types.h>  // Linux defines ssize_t here
#include <syslog.h>
#include <unistd.h>

#else

#pragma message("Unsupported platform")

#endif
