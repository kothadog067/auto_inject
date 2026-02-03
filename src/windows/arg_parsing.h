#pragma once

#include <windows.h>

wchar_t **parse_command_line_to_argv(const wchar_t *command_line, int *argc_out);
