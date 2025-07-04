#!/bin/bash

# Examples
# Allow: DD_ALLOW=true ./run_with_lua_file.sh dd_allow.lua /bin/true
# Deny: DD_ALLOW=false ./run_with_lua_file.sh dd_allow.lua /bin/true
# Many rules (check many_rules.lua): DD_ALLOW=true ./run_with_lua_file.sh many_rules.lua /bin/true

LUA_SCRIPT=$1
shift || true

# Support passing multiple words as CMD
CMD=("$@")
if [[ ${#CMD[@]} -eq 0 ]]; then
  CMD=(/bin/true)
fi

COMPILED_FILE="$LUA_SCRIPT.luac"
luac -o "$COMPILED_FILE" "$LUA_SCRIPT"

export DD_INJECT_RULE_FILE="$COMPILED_FILE"
export DD_APM_INSTRUMENTATION_DEBUG=1

LD_PRELOAD=./src/launcher.preload.so "${CMD[@]}"

