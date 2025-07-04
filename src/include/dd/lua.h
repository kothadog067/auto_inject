#pragma once

#include <stdbool.h>

/**
 * @brief Evaluate a Lua expression from a string
 *
 * @param expression The Lua expression to evaluate
 * @return true if the expression evaluates to true, false otherwise
 */
bool lua_eval_string(const char *expression);

/**
 * @brief Evaluate a Lua expression from a compiled file (luac)
 *
 * @param compiled_file The path to the compiled Lua file (luac)
 * @return true if the expression evaluates to true, false otherwise
 */
bool lua_eval_compiled_file(const char *compiled_file);
