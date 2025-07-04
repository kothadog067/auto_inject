#!/bin/bash

# Examples
# Allow: DD_ALLOW=true ./run_with_lua_expr.sh dd_allow.lua /bin/true
# Deny: DD_ALLOW=false ./run_with_lua_expr.sh dd_allow.lua /bin/true
# Many rules (check many_rules.lua): DD_ALLOW=true ./run_with_lua_expr.sh many_rules.lua /bin/true

LUA_SCRIPT=$1
shift || true

# Support passing multiple words as CMD
CMD=("$@")
if [[ ${#CMD[@]} -eq 0 ]]; then
  CMD=(/bin/true)
fi

export DD_INJECT_RULE="$(< "$LUA_SCRIPT")"
export DD_APM_INSTRUMENTATION_DEBUG=1

LD_PRELOAD=./src/launcher.preload.so "${CMD[@]}"
