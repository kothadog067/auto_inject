"""BUILD file for flatcc (FlatBuffers for C)."""

package(default_visibility = ["//visibility:public"])

# Runtime library
cc_library(
    name = "flatcc_runtime",
    srcs = glob([
        "src/runtime/*.c",
    ]),
    hdrs = glob([
        "include/flatcc/*.h",
        "include/flatcc/portable/*.h",
        "include/flatcc/reflection/*.h",
    ]),
    includes = ["include"],
    strip_include_prefix = "include",
    alwayslink = True,
    linkstatic = True,
)

# Builder library
cc_library(
    name = "flatcc_builder",
    srcs = glob([
        "src/runtime/*.c",
    ]),
    hdrs = glob([
        "include/flatcc/*.h",
        "include/flatcc/portable/*.h",
    ]),
    includes = ["include"],
    strip_include_prefix = "include",
)

# Main library (combines runtime and builder)
cc_library(
    name = "flatcc",
    deps = [
        ":flatcc_builder",
        ":flatcc_runtime",
    ],
)
