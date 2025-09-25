#pragma once
#include <wchar.h>

// `CommandLineToArgvW` is an API from `SHELL32.dll`. At the point where our library is injected we
// only have access to `KERNEL32.dll` functions. That's why we need to implement the equivalent of
// `CommandLineToArgvW`.
//
// Sources:
//  - <https://daviddeley.com/autohotkey/parameters/parameters.htm#WIN>
//  - <https://learn.microsoft.com/en-us/previous-versions/17w5ykft(v=vs.85)>
//  - <https://gitlab.winehq.org/wine/wine/-/blob/5a66eab72/dlls/shcore/main.c#L291>
wchar_t **cmdline_to_argv(const wchar_t *cmdline, int *argc);
