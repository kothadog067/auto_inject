#pragma once

// Setters used by init to configure the global config object.
static void set_is_debug();
static void set_is_enabled();

// str should be null terminated
static int is_falsy(const char *str);
