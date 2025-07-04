#include <stdbool.h>
#include <string.h>

#include <lauxlib.h>
#include <lua.h>
#include <lualib.h>

#include <dd/languages.h>
#include <dd/log.h>

extern char **environ;

#define lua_isbool(L, i) (lua_type(L, i) == LUA_TBOOLEAN)

#define MAX_INSTRUCTIONS 100000  // Max number of instructions to execute

typedef struct {
  int count;
} instr_counter_t;

static void instruction_limit_hook(lua_State *L, lua_Debug *ar) {
  (void)ar;
  instr_counter_t *counter = lua_getextraspace(L);
  counter->count++;

  if (counter->count > MAX_INSTRUCTIONS) {
    luaL_error(L, "script aborted: instruction limit exceeded");
  }
}

static int lua_panic_handler(lua_State *L) {
  DD_LOG_ERROR("Lua panic: %s", lua_tostring(L, -1));
  return 0;
}

static void register_filtered_functions(
    lua_State *L,
    const char *lib_name,
    lua_CFunction lib_func,
    const char *allowed_functions[]
) {
    // Create a temporary Lua state to load the library
    lua_State *temp_L = luaL_newstate();

    // Load the named library
    if (lib_name) {
        luaL_requiref(temp_L, lib_name, lib_func, 1);
        lua_pop(temp_L, 1); // Pop the library table

        // Create the destination table in L
        lua_newtable(L);

        // Copy the allowed functions
        for (int i = 0; allowed_functions[i]; i++) {
            lua_getglobal(temp_L, lib_name);
            lua_getfield(temp_L, -1, allowed_functions[i]);
            if (lua_isfunction(temp_L, -1)) {
                lua_pushvalue(temp_L, -1);
                lua_xmove(temp_L, L, 1);
                lua_setfield(L, -2, allowed_functions[i]);
            }
            lua_pop(temp_L, 2); // Pop function and library table
        }
        // Install the filtered table in the globals
        lua_setglobal(L, lib_name);
    } else {
        // Special case: global functions
        lib_func(temp_L);
        // Copy the allowed functions as globals
        for (int i = 0; allowed_functions[i]; i++) {
            lua_getglobal(temp_L, allowed_functions[i]);
            if (lua_isfunction(temp_L, -1)) {
                lua_pushvalue(temp_L, -1);
                lua_xmove(temp_L, L, 1);
                lua_setglobal(L, allowed_functions[i]);
            }
            lua_pop(temp_L, 1); // Pop function
        }
    }
    lua_close(temp_L);
}

void register_allowed_libs(lua_State *L) {
  const char *base_functions[] = {"type", "tonumber", "tostring", "next", "pairs", "ipairs", NULL};
  register_filtered_functions(L, NULL, luaopen_base, base_functions);

  const char *string_functions[] = {"len",   "sub",    "upper", "lower",   "byte", "char", "find",
                                    "match", "gmatch", "gsub",  "reverse", "rep",  NULL};
  register_filtered_functions(L, LUA_STRLIBNAME, luaopen_string, string_functions);
}

static void register_globals(lua_State *L) {
  lua_pushstring(L, language_name());
  lua_setglobal(L, "language");

  lua_pushstring(L, language_version());
  lua_setglobal(L, "language_version");

  // Pass env vars starting with DD_
  lua_newtable(L);  // Create a new table
  for (char **env = environ; *env; ++env) {
    char *entry = *env;

    // Check the env name starts with DD_
    if (strncmp(entry, "DD_", 3) != 0) {
      continue;
    }

    char *sep = strchr(entry, '=');
    if (sep) {
      *sep = '\0';
      lua_pushstring(L, sep + 1);  // Value after '='
      lua_setfield(L, -2, entry);  // Key before '='
      *sep = '=';                  // Restore separator
    }
  }
  lua_setglobal(L, "env");
}

static void install_instruction_limit_hook(lua_State *L) {
  instr_counter_t *counter = lua_getextraspace(L);
  counter->count = 0;

  // Call the hook every 1000 instructions
  lua_sethook(L, instruction_limit_hook, LUA_MASKCOUNT, 1000);
}

static lua_State *new_state() {
  lua_State *L = luaL_newstate();
  lua_atpanic(L, lua_panic_handler);  // install panic handler
  install_instruction_limit_hook(L);  // limit script execution (e.g. infinite loops)

  register_allowed_libs(L);  // load selected safe standard libraries
  register_globals(L);       // set globals

  return L;
}

static bool do_eval(lua_State *L) {
  bool result = true;

  if (lua_pcall(L, 0, 1, 0) != LUA_OK) {
    DD_LOG_ERROR("Lua runtime error: %s", lua_tostring(L, -1));
    return false;
  }

  if (lua_isboolean(L, -1)) {
    result = lua_toboolean(L, -1);
    DD_LOG_INFO("Expression result: %s", result ? "true" : "false");
  } else {
    DD_LOG_ERROR("Expression result is not a boolean.");
  }

  return result;
}

bool lua_eval_string(const char *expression) {
  lua_State *L = new_state();
  bool result = false;

  // Load the string (syntax check only)
  if (luaL_loadstring(L, expression) == LUA_OK) {
    result = do_eval(L);
  } else {
    DD_LOG_ERROR("Lua syntax error: %s", lua_tostring(L, -1));
  }

  // Cleanup Lua stack and state
  lua_pop(L, 1);
  lua_close(L);

  return result;
}

bool lua_eval_compiled_file(const char *compiled_file) {
  FILE *file = fopen(compiled_file, "rb");
  if (!file) {
    DD_LOG_ERROR("Error opening file: %s", compiled_file);
    return false;
  }

  // Read the file content
  fseek(file, 0, SEEK_END);
  size_t filesize = (size_t)ftell(file);
  fseek(file, 0, SEEK_SET);

  if (filesize > 32 * 1024) { // 32 Kb
    DD_LOG_ERROR("File too large: %s", compiled_file);
    fclose(file);
    return false;
  }

  char bytecode[32 * 1024];
  fread(bytecode, 1, filesize, file);
  fclose(file);

  lua_State *L = new_state();
  bool result = false;

  // Load the bytecode into Lua
  if (luaL_loadbuffer(L, bytecode, filesize, compiled_file) == LUA_OK) {
    result = do_eval(L);
  } else {
    DD_LOG_ERROR("Error while loading the bytecode: %s", lua_tostring(L, -1));
  }

  // Cleanup Lua stack and state
  lua_pop(L, 1);
  lua_close(L);

  return result;
}
