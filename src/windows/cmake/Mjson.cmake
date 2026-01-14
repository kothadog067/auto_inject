# Configure and fetch mjson library
# mjson is a lightweight JSON parser
include(FetchContent)

FetchContent_Declare(
  mjson
  GIT_REPOSITORY https://github.com/cesanta/mjson.git
  GIT_TAG 032a2eaca1a989e56d88218f2a3cb91a68afebe8 #v1.2.7
  OVERRIDE_FIND_PACKAGE
)

FetchContent_MakeAvailable(mjson)

# mjson doesn't provide its own CMakeLists.txt, so create the target manually
add_library(mjson STATIC)

target_sources(mjson
  PUBLIC
    FILE_SET mjson_public_headers
    TYPE HEADERS
    BASE_DIRS ${mjson_SOURCE_DIR}/src
    FILES 
      ${mjson_SOURCE_DIR}/src/mjson.h
  PRIVATE
    ${mjson_SOURCE_DIR}/src/mjson.c
)

add_library(mjson::lib ALIAS mjson)

