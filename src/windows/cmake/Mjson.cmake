# Configure and fetch mjson library
# mjson is a lightweight JSON parser

include(FetchContent)

FetchContent_Declare(
  mjson
  GIT_REPOSITORY https://github.com/cesanta/mjson.git
  GIT_TAG 032a2eaca1a989e56d88218f2a3cb91a68afebe8 #v1.2.7
  SOURCE_SUBDIR .
)

FetchContent_MakeAvailable(mjson)

# mjson doesn't provide its own CMakeLists.txt, so create the target manually
add_library(mjson STATIC
  ${mjson_SOURCE_DIR}/src/mjson.c
)

add_library(mjson::lib ALIAS mjson)

target_include_directories(mjson
  PUBLIC
    ${mjson_SOURCE_DIR}/src
)
