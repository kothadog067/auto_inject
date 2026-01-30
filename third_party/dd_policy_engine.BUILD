"""BUILD file for dd-policy-engine (libpolicies)."""

package(default_visibility = ["//visibility:public"])

cc_library(
    name = "dd_policy_engine",
    srcs = glob(
        [
            "c/src/**/*.c",
            "c/src/**/*.h",  # Private headers
        ],
        exclude = [
            "c/src/**/test_*.c",  # Test files
            "c/src/**/*_test.c",  # Test files
            "c/src/**/basic-debugger.c",  # Debug utility with main()
        ],
    ),
    hdrs = glob([
        "c/include/**/*.h",  # Public headers only
    ]),
    includes = [
        "c/include",
        "c/src",
        "c/src/schema",
    ],
    strip_include_prefix = "c/include",
    linkopts = ["-lm"],
    deps = ["@flatcc//:flatcc_runtime"],
    alwayslink = True,
    linkstatic = True,
)

# Alias for libpolicies
cc_library(
    name = "policies",
    deps = [":dd_policy_engine"],
)
