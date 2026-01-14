include(FetchContent)

# Configure dd-policy-engine to use a static CRT on Windows
set(DD_POLICY_ENABLE_STATIC_CRT ON CACHE BOOL "" FORCE)

FetchContent_Declare(
  dd-policy-engine
  GIT_REPOSITORY https://github.com/DataDog/dd-policy-engine.git
  GIT_TAG 81e7d3c6f11c0859f58f28d2585a42c336a45901 #v0.1.3
  OVERRIDE_FIND_PACKAGE
)

FetchContent_MakeAvailable(dd-policy-engine)
