include(FetchContent)

# Configure dd-policy-engine to use a static CRT on Windows
set(DD_POLICY_ENABLE_STATIC_CRT ON CACHE BOOL "" FORCE)

FetchContent_Declare(
  dd-policy-engine
  GIT_REPOSITORY https://github.com/DataDog/dd-policy-engine.git
  GIT_TAG v0.1.7
  OVERRIDE_FIND_PACKAGE
)

FetchContent_MakeAvailable(dd-policy-engine)
