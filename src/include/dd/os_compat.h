#pragma once

#ifdef _WIN32

#include <process.h>
#include "win_syslog_compat.h"

#define strncasecmp _strnicmp
#define strcasecmp _stricmp
#define getpid _getpid

#else

#include <syslog.h>
#include <unistd.h>

#endif
