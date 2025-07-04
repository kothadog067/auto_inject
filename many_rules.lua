-- Polyfill for math.max
math = {
  max = function(a, b)
    if a > b then return a else return b end
  end
}

-- Helper: compare if language_version >= a given version prefix
local function version_at_least(current, required)
    local function split(v)
      local t = {}
      for num in string.gmatch(v, "%d+") do
        t[#t+1] = tonumber(num)
      end
      return t
    end

    local c = split(current)
    local r = split(required)

    for i = 1, math.max(#c, #r) do
      local cv = c[i] or 0
      local rv = r[i] or 0
      if cv > rv then return true end
      if cv < rv then return false end
    end
    return true
  end

  -- Shortcut aliases
  local lang = language
  local ver = language_version
  local e = env or {}

  -- Rule 1: Basic PHP rule
  if lang == "php" and ver == "42" and e.DD_SHOULD_INJECT == "true" then
    return true
  end

  -- Rule 2: Aggressive mode for Python >= 3.10
  if version_at_least(ver, "3.10") and lang == "python" and e.DD_INJECT_MODE == "aggressive" then
    return true
  end

  -- Rule 3: Node.js in production mode, >= v16
  if lang == "nodejs" and version_at_least(ver, "16.0") and e.DD_ENV == "production" then
    return true
  end

  -- Rule 4: Java 17 with profiling enabled
  if lang == "java" and string.sub(ver, 1, 2) == "17" and e.DD_ENABLE_PROFILING == "1" then
    return true
  end

  -- Rule 5: Services starting with "critical" in Ruby
  if lang == "ruby" and e.DD_SERVICE_NAME and string.sub(e.DD_SERVICE_NAME, 1, 8) == "critical" then
    return true
  end

  -- Rule 6: Go >= 1.18 using rule set v2
  if lang == "go" and version_at_least(ver, "1.18") and e.DD_INJECT_RULE_SET == "v2" then
    return true
  end

  -- Rule 7: Rust with full backtrace and tracing enabled
  if lang == "rust" and e.DD_TRACER_ENABLED == "1" and e.DD_RUST_BACKTRACE == "full" then
    return true
  end

  -- Rule 8: DotNet 6 with optimized boot flag
  if lang == "dotnet" and string.sub(ver, 1, 2) == "6." and e.DD_OPTIMIZED_BOOT == "true" then
    return true
  end

  -- Rule 9: Perl or Lua enabled via custom flag
  if (lang == "perl" or lang == "lua") and e.DD_CUSTOM_FLAG == "inject" then
    return true
  end

  -- Rule 10: PHP 7.4 when cache is not disabled
  if lang == "php" and string.sub(ver, 1, 3) == "7.4" and e.DD_DISABLE_CACHE ~= "true" then
    return true
  end

  -- Rule 11: Python in env "testing" with a special marker
  if lang == "python" and e.DD_SPECIAL_CONDITION == "42" and e.DD_ENV == "testing" then
    return true
  end

  -- Rule 12: Python + VIRTUAL_ENV + SHIMMED
  if lang == "python" and e.VIRTUAL_ENV and e.DD_SHIMMED == "1" then
    return true
  end

  -- Rule 13: Staging + Canary release
  if e.DD_ENV == "staging" and e.DD_RELEASE_STAGE == "canary" then
    return true
  end

  -- Rule 14: If PATH includes '/layers/datadog'
  if e.PATH and string.find(e.PATH, "/layers/datadog") then
    return true
  end

  -- Rule 15: Java options containing "dd-inject"
  if lang == "java" and e.JAVA_TOOL_OPTIONS and string.find(e.JAVA_TOOL_OPTIONS, "dd%-inject") then
    return true
  end

  -- Rule 16: Experimental feature 42
  if e.DD_EXPERIMENTAL_FEATURE_42 == "enabled" then
    return true
  end

  -- Rule 17: Elixir with full sampling
  if lang == "elixir" and e.DD_TRACE_SAMPLING == "full" then
    return true
  end

  -- Rule 18: Inject count exceeds threshold
  if e.DD_INJECTION_COUNT and tonumber(e.DD_INJECTION_COUNT) and tonumber(e.DD_INJECTION_COUNT) > 100 then
    return true
  end

  -- Rule 19: Specific region + Python 3.11
  if lang == "python" and string.sub(ver, 1, 4) == "3.11" and e.DD_REGION == "eu-west-3" then
    return true
  end

  -- Rule 20: Agent version 7.x on ARM64
  if e.DD_AGENT_VERSION and string.sub(e.DD_AGENT_VERSION, 1, 2) == "7." and e.DD_HOST_ARCH == "arm64" then
    return true
  end

  -- Rule 21: Disable if DD_SKIP_INJECT is true
  if e.DD_SKIP_INJECT == "true" then
    return false
  end

  -- Rule 22: Disable for PHP with DD_DISABLE_HOOKS
  if lang == "php" and e.DD_DISABLE_HOOKS == "1" then
    return false
  end

  -- Rule 23: Disable for Node.js with DD_NO_PATCH
  if lang == "nodejs" and e.DD_NO_PATCH == "yes" then
    return false
  end

  -- Rule 24: Go 1.22 with build tags containing "datadog"
  if lang == "go" and ver == "1.22" and e.DD_BUILD_TAGS and string.find(e.DD_BUILD_TAGS, "datadog") then
    return true
  end

  -- Rule 25: Host rollout by hash mod 10 == 0
  if e.DD_HOST_ID then
    local id = tonumber(string.match(e.DD_HOST_ID, "%d+"))
    if id and id % 10 == 0 then
      return true
    end
  end

  -- Rule 26: fallback for Python + non-empty env
  if lang == "python" and string.sub(ver, 1, 2) == "3." and e.DD_ENV and #e.DD_ENV > 0 then
    return true
  end

  -- Rule 27-30: Table-driven rules
  local matrix = {
    {lang = "python", ver = "3.11", envkey = "DD_TRACE_ENABLED", val = "1"},
    {lang = "nodejs", ver = "20.5", envkey = "DD_PROFILING", val = "true"},
    {lang = "php", ver = "8.1", envkey = "DD_AUTOLOAD", val = "enabled"},
    {lang = "go", ver = "1.20", envkey = "DD_DYNAMIC", val = "on"},
  }

  for _, r in ipairs(matrix) do
    if lang == r.lang and ver == r.ver and e[r.envkey] == r.val then
      return true
    end
  end


  if env.DD_ALLOW == "true" then
    return true
  end

  -- Default fallback
  return false
