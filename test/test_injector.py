import os

import pytest

from .conftest import scrub_logs, filter_origin_process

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
def test_disabled(base_image, build_base, shell, is_musl):
    logs = build_base.run(
        [
            shell,
            "-c",
            "ls /opt/datadog/apm/inject/",
        ],
        env={
            "DD_INSTRUMENT_SERVICE_WITH_APM": "false",
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    logs = logs.decode()
    assert "debug enabled\nflag set, not injecting\n" in logs
    assert "process" in logs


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
        filter_origin_process(scrub_logs(logs))
        == """debug enabled
waiting...
calling go processor
{"level":"debug","ts": TIMESTAMP,"caller":"process/main.go:NNN","msg":"starting process","command":"process"}
{"level":"debug","ts": TIMESTAMP,"caller":"process/main.go:NNN","msg":"arguments","command":"process","inFilename":"/usr/bin/ls","envs":["DD_APM_INSTRUMENTATION_DEBUG=true"]}
{"level":"debug","ts": TIMESTAMP,"caller":"process/main.go:NNN","msg":"not injecting; on deny list","command":"process"}
{"level":"debug","ts": TIMESTAMP,"caller":"process/main.go:NNN","msg":"exiting process","command":"process"}
done waiting!"""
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


def test_no_process_binary(base_image, build_base, injector_version):
    """
    When the process binary does not exist
        Then the hook should not break the application
    """
    logs = build_base.run(
        [
            "/bin/bash",
            "-c",
            "rm /opt/datadog/apm/inject/process && ls /opt/datadog/apm/inject/",
        ],
    )
    logs = logs.decode()
    if injector_version == "c":
        # C version print out "error reading file /tmp/dd_process_info_6b297beb-fea4-3a0e-4146-acf71796cdd6"
        logs = "\n".join([l for l in logs.split("\n") if not l.startswith("error")])
    assert logs == "libdd_hook_rust.so\nlibdd_hook_rust_musl.so\nrun\n"


def test_bad_process_binary(base_image, build_base, injector_version):
    """
    When the process binary does not exist
        Then the hook should not break the application
    """
    logs = build_base.run(
        [
            "/bin/bash",
            "-c",
            "rm /opt/datadog/apm/inject/process && touch /opt/datadog/apm/inject/process && ls /opt/datadog/apm/inject/",
        ],
    )
    logs = logs.decode()
    if injector_version == "c":
        # C version print out "error reading file /tmp/dd_process_info_6b297beb-fea4-3a0e-4146-acf71796cdd6" twice
        logs = "\n".join([l for l in logs.split("\n") if not l.startswith("error")])
    assert logs == "libdd_hook_rust.so\nlibdd_hook_rust_musl.so\nprocess\nrun\n"


@pytest.mark.parametrize(
    ("base_image_dockerfile", "image_prefix"), [("RUN apt-get update && apt-get install -y python3\n", "python3")]
)
def test_non_utf8_env(base_image, build_base, injector_version, base_image_dockerfile, image_prefix):
    """
    The hook and injector process handle non utf-8 envs correctly
    """
    logs = build_base.run(
        [
            "/bin/bash",
            "-c",
            "A=$(echo -e '\\xff') python3 -c 'import os; print(os.environb[b\"A\"] == b\"\\xff\")'",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    logs = logs.decode()
    scrubbed = scrub_logs(filter_origin_process(logs))
    assert """debug enabled
waiting...
calling go processor
{"level":"debug","ts": TIMESTAMP,"caller":"process/main.go:NNN","msg":"starting process","command":"process"}
""" in scrubbed
    assert scrubbed.endswith(
        """{"level":"error","ts": TIMESTAMP,"caller":"process/main.go:NNN","msg":"error when parsing","command":"process","error":"python3: no language support found","stacktrace":"main.processCmd\\n\\t/src/preload_go/cmd/process/main.go:NNN\\nmain.main\\n\\t/src/preload_go/cmd/process/main.go:NNN\\nruntime.main\\n\\t/usr/local/go/src/runtime/proc.go:NNN"}
{"level":"debug","ts": TIMESTAMP,"caller":"process/main.go:NNN","msg":"exiting process","command":"process"}
done waiting!
True"""
    )


def test_arguments_envs(base_image, build_base):
    logs = build_base.run(
        [
            "/bin/bash",
            "-c",
            "ENV=☠️ ls /opt/datadog/apm/inject/process",
        ],
    )
    logs = logs.decode()
    assert logs == "/opt/datadog/apm/inject/process\n"


def alpine_image_gcc(alpine_version):
    return f"""
FROM alpine:{alpine_version}

# Currently the injector requires libgcc to be present on the system
RUN apk add libgcc
"""


@pytest.mark.parametrize("library_dockerfile,is_musl", [(alpine_image_gcc("3.14"), True)])
def test_musl_disabled(build_library_image, library_dockerfile, is_musl):
    logs = build_library_image.run(
        [
            "/bin/sh",
            "-c",
            "ls",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_INSTRUMENT_SERVICE_WITH_APM": "false",
            "LD_PRELOAD": "/opt/datadog/apm/inject/libdd_hook_rust_musl.so",
        },
    )
    logs = logs.decode()
    assert "debug enabled\nflag set, not injecting\n" in logs
