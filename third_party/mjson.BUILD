"""BUILD file for mjson library."""

package(default_visibility = ["//visibility:public"])

cc_library(
    name = "mjson",
    srcs = ["src/mjson.c"],
    hdrs = ["src/mjson.h"],
    includes = ["src"],
    strip_include_prefix = "src",
    alwayslink = True,
    linkstatic = True,
)
