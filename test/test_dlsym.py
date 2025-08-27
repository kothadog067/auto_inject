import pytest


def debian_11_patched():
    return """
FROM debian:11

RUN apt update && apt install -y binutils
"""


def debian_13_patched():
    return """
FROM debian:13

RUN apt update && apt install -y binutils
"""


@pytest.mark.parametrize(
    "base_image,expected_log",
    [
        ("busybox:1.34", "sigaction found, using method libc_dlsym"),
        ("busybox:1.36", "sigaction found, using method dlsym"),
        ("debian:11", "sigaction found, using method libc_dlsym"),
        ("debian:13", "sigaction found, using method dlsym"),
        ("alpine:3.15", "sigaction found, using method dlsym"),
        ("alpine:3.22", "sigaction found, using method dlsym"),
    ],
)
def test_dlsym(build_base, expected_log):
    stdout, stderr = build_base.run(
        [
            "/bin/true",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
        },
    )
    assert expected_log in stderr


@pytest.mark.parametrize(
    "library_dockerfile,expected_log",
    [
        (
            debian_11_patched(),
            "could not find real sigaction using method libc_dlsym, using fallback",
        ),
        (
            debian_13_patched(),
            "could not find real sigaction using method dlsym, using fallback",
        ),
    ],
)
def test_dlsym_symbol_not_found(build_library_image, library_dockerfile, expected_log):
    stdout, stderr = build_library_image.run(
        [
            "/bin/sh",
            "-c",
            # HACK: we patch the launcher.preload.so to change the value of the global const char *sigaction_symbol_name = "sigaction";
            (
                "offset=$(strings -t d /opt/datadog/apm/inject/launcher.preload.so | grep -m1 sigaction | cut -d' ' -f2) && "
                "echo OFFSET: $offset && "
                'printf "xigaction" | dd of=/opt/datadog/apm/inject/launcher.preload.so bs=1 seek=$offset conv=notrunc status=none && '
                "/bin/true"
            ),
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
        },
    )
    assert expected_log in stderr
