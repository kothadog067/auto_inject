#pragma once

#include <stdarg.h>

#include <dd/arena.h>

/**
 * @brief concatenates multiple strings using a va_list.
 *
 * This function allocates a new string in the arena by concatenating
 * all the strings passed through the variable argument list. The list
 * must be NULL-terminated.
 *
 * @param arena the arena used for memory allocation
 * @param args  a va_list containing the strings to concatenate
 * @return a pointer to the concatenated string stored in the arena
 */
char *arena_str_concat_va(arena_t *arena, va_list args);

/**
 * @brief concatenates multiple strings into a single one.
 *
 * This function allocates a new string in the arena by concatenating
 * all the strings passed as arguments. The list of strings must be
 * NULL-terminated.
 *
 * @param arena the arena used for memory allocation
 * @param ...   the strings to concatenate (must be NULL-terminated)
 * @return a pointer to the concatenated string stored in the arena
 */
char *arena_str_concat(arena_t *arena, ...);

/**
 * @brief duplicates a string into the arena.
 *
 * @param arena the arena used for memory allocation
 * @param str the string to duplicate
 * @return a pointer to the duplicated string stored in the arena
 */
char *arena_str_dup(arena_t *arena, const char *str);
