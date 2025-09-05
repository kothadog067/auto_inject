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
        ("busybox:1.34", "using 'DD_DLSYM_LIBC_DLSYM' for dlsym"),
        ("busybox:1.36", "using 'DD_DLSYM_DLSYM' for dlsym"),
        ("debian:11", "using 'DD_DLSYM_LIBC_DLSYM' for dlsym"),
        ("debian:13", "using 'DD_DLSYM_DLSYM' for dlsym"),
        ("alpine:3.15", "using 'DD_DLSYM_DLSYM' for dlsym"),
        ("alpine:3.22", "using 'DD_DLSYM_DLSYM' for dlsym"),
    ],
)
def test_dlsym(build_base, expected_log):
    stdout, stderr = build_base.run(
        [
            "/bin/sh",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
        },
    )
    assert expected_log in stderr


@pytest.mark.parametrize(
    "library_dockerfile,expected_logs",
    [
        (
            debian_11_patched(),
            [
                "using 'DD_DLSYM_LIBC_DLSYM' for dlsym",
                "could not find real sigaction, using fallback",
            ],
        ),
        (
            debian_13_patched(),
            [
                "using 'DD_DLSYM_DLSYM' for dlsym",
                "could not find real sigaction, using fallback",
            ],
        ),
    ],
)
def test_dlsym_symbol_not_found(build_library_image, library_dockerfile, expected_logs):
    stdout, stderr = build_library_image.run(
        [
            "/bin/sh",
            "-c",
            # HACK: we patch the launcher.preload.so to change the value of the global const char *sigaction_symbol_name = "sigaction";
            (
                "rm -f /etc/ld.so.preload && "
                "offset=$(strings -t d /opt/datadog/apm/inject/launcher.preload.so | grep -m1 sigaction | cut -d' ' -f2) && "
                "echo OFFSET: $offset && "
                'printf "xigaction" | dd of=/opt/datadog/apm/inject/launcher.preload.so bs=1 seek=$offset conv=notrunc status=none && '
                "LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so /bin/sh"
            ),
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    for expected_log in expected_logs:
        assert expected_log in stderr
