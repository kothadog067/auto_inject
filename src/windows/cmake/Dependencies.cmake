include_guard(GLOBAL)

include(FetchContent)

# Configure dd-policy-engine to use a static CRT on Windows
set(DD_POLICY_ENABLE_STATIC_CRT ON CACHE BOOL "" FORCE)

FetchContent_Declare(
  DD_POLICY_ENGINE
  GIT_REPOSITORY https://github.com/DataDog/dd-policy-engine.git
  GIT_TAG main
)

FetchContent_MakeAvailable(DD_POLICY_ENGINE)
