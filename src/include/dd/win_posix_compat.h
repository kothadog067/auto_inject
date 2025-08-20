#pragma once

#ifdef _WIN32
    #include <process.h>
    #define strncasecmp _strnicmp
    #define strcasecmp  _stricmp
    #define getpid _getpid
#endif

