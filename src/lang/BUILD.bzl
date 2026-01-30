"""Macros for language support libraries."""

def lang_library(name, srcs, hdrs):
    """Creates a standard language support library.

    Args:
        name: The name of the language (e.g., "dotnet", "nodejs")
        srcs: List of C source files relative to the lang subdirectory
        hdrs: List of header files relative to the lang subdirectory
    """
    native.cc_library(
        name = name,
        srcs = [name + "/" + src for src in srcs],
        hdrs = [name + "/" + hdr for hdr in hdrs],
        deps = ["//src:libinject_hdrs"],
    )
