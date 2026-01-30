"""Module extension for third-party C libraries.

This extension manages C libraries that are not available in Bazel Central Registry (BCR).

Custom dependencies:
- mjson: Lightweight JSON parser (no BCR alternative chosen yet, could migrate to cjson)
- flatcc: FlatBuffers for C (no BCR alternative chosen yet, could migrate to flatbuffers)
- dd_policy_engine: DataDog policy engine (proprietary, must remain custom)

For BCR dependencies, see MODULE.bazel instead.
"""

load("@bazel_tools//tools/build_defs/repo:http.bzl", "http_archive")

def _third_party_deps_impl(module_ctx):
    """Implementation of third_party_deps extension."""

    # mjson - Lightweight JSON parser
    # Could be replaced with cjson from BCR for better long-term maintenance
    http_archive(
        name = "mjson",
        build_file = Label("//third_party:mjson.BUILD"),
        sha256 = "925550f711bc31cbb8f6e2548ed89931ae7138bfb5c9c83be7d2e6900e18daad",
        strip_prefix = "mjson-1.2.7",
        urls = [
            "https://github.com/cesanta/mjson/archive/refs/tags/1.2.7.tar.gz",
        ],
    )

    # flatcc - FlatBuffers for C (using master for latest features)
    http_archive(
        name = "flatcc",
        build_file = Label("//third_party:flatcc.BUILD"),
        sha256 = "2d81ece859a52b205da3b91564d8a07b213c3fa9a3967b4caff9a26e702c9cca",
        strip_prefix = "flatcc-e3e44836c5f625b5532586ddce895f8b5e36a212",
        urls = [
            "https://github.com/dvidelabs/flatcc/archive/e3e44836c5f625b5532586ddce895f8b5e36a212.tar.gz",
        ],
    )

    # dd-policy-engine (libpolicies)
    http_archive(
        name = "dd_policy_engine",
        build_file = Label("//third_party:dd_policy_engine.BUILD"),
        sha256 = "52a70bf6e66eebc0c3ed0413becb0efe1ca25af56a8654bbae5423b467270dcc",
        strip_prefix = "dd-policy-engine-0.1.3",
        urls = [
            "https://github.com/DataDog/dd-policy-engine/archive/refs/tags/v0.1.3.tar.gz",
        ],
    )

    return module_ctx.extension_metadata(
        reproducible = True,
        root_module_direct_deps = ["mjson", "flatcc", "dd_policy_engine"],
        root_module_direct_dev_deps = [],
    )

third_party_deps = module_extension(
    implementation = _third_party_deps_impl,
)
