import re
import pytest

@pytest.mark.parametrize(
    "base_image,expected_log",
    [
        ("busybox:1.34", "sigaction found, using method libc_dlsym"),
        ("busybox:1.36", "sigaction found, using method dlsym"),
        ("debian:10", "sigaction found, using method libc_dlsym"),
        ("debian:13", "sigaction found, using method dlsym"),
        ("alpine:3.15", "sigaction found, using method dlsym"),
        ("alpine:3.22", "sigaction found, using method dlsym"),
    ],
)
def test_dlsym(build_base, expected_log):
    stdout, stderr = build_base.run(
        [
            "/bin/sh",
            "-c",
            "/bin/ls",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
        },
    )
    assert expected_log in stderr
