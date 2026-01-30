"""Macros for C unit tests."""

load("@rules_cc//cc:defs.bzl", "cc_test")

def c_unit_test(name, extra_deps = [], **kwargs):
    """Create a C unit test with standard setup.

    Args:
        name: Test name (test_<name>)
        extra_deps: Additional dependencies beyond standard set
        **kwargs: Additional cc_test arguments
    """
    cc_test(
        name = name,
        srcs = [name + ".c", "test_main.c"],
        copts = ["-D_GNU_SOURCE"],
        linkstatic = True,
        deps = [
            ":test_utils",
            ":utest",
            "//src:libinject",
        ] + extra_deps,
        **kwargs
    )
