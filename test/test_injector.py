import os
import re

import pytest


def _scrub_logs(s: str) -> str:
    s = re.sub('"ts":[0-9]+.[0-9]+', '"ts": TIMESTAMP', s)
    s = re.sub("main.go:[0-9]+", "main.go:NNN", s)
    return s


@pytest.mark.parametrize("shell", ["/bin/bash", "/bin/sh"])
@pytest.mark.parametrize(
    "base_image",
    [
        "ubuntu:20.04",
        "ubuntu:22.04",
        "centos:8",
        "debian:10",
        "debian:12",
        "fedora:37",
        "fedora:40",
    ],
)
def test_disabled(base_image, build_base, shell):
    logs = build_base.run(
        [
            shell,
            "-c",
            "ls home",
        ],
        env={
            "DD_INSTRUMENT_SERVICE_WITH_APM": "false",
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    assert logs.decode().startswith("debug enabled\nflag set, not injecting\n")


def test_deny_list(base_image, build_base):
    """
    When a program is run that is on the deny list (like `ls`)
        Then the program should be ignored
    """
    logs = build_base.run(
        [
            "/bin/bash",
            "-c",
            "ls home",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    logs = logs.decode()
    assert (
        _scrub_logs(logs)
        == """debug enabled
waiting...
calling go processor
{"level":"debug","ts": TIMESTAMP,"caller":"process/main.go:NNN","msg":"starting process"}
{"level":"debug","ts": TIMESTAMP,"caller":"process/main.go:NNN","msg":"arguments","inFilename":"/usr/bin/ls","envs":["DD_APM_INSTRUMENTATION_DEBUG=true"]}
{"level":"debug","ts": TIMESTAMP,"caller":"process/main.go:NNN","msg":"not injecting; on deny list"}
{"level":"debug","ts": TIMESTAMP,"caller":"process/main.go:NNN","msg":"exiting process"}
done waiting!
"""
    )


@pytest.mark.skipif(
    "TEST_TIMEOUT" not in os.environ,
    reason="TEST_TIMEOUT not set in environment",
)
def test_timeout(base_image, build_base):
    """
    Add a time.Sleep(2 * time.Second) to main.go for the go processor and run this test.
    """
    logs = build_base.run(
        [
            "/bin/bash",
            "-c",
            "ls /opt/datadog/apm/inject/process",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    logs = logs.decode()
    assert "timed out" in logs
    assert "/opt/datadog/apm/inject/process" in logs
