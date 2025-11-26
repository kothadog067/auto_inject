import pytest
import subprocess
from .docker import docker_build


@pytest.fixture(scope="session")
def build_crash_tester_musl(tmp_path_factory):
    dockerfile = """
FROM alpine:3.22
WORKDIR /src
RUN apk add build-base patchelf
COPY ./test/crash_tester/ ./crash_tester/
COPY ./test/crasher_fork/ ./crasher_fork/
COPY ./test/init_no_reap/ ./init_no_reap/
RUN cd crash_tester && make
RUN cd crasher_fork && make
RUN cd init_no_reap && make
"""
    dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)

    return docker_build(
        "dd-inject-crash-tester-musl",
        dockerfile_path,
        ".",
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )


@pytest.fixture(scope="session")
def build_crash_tester_glibc(tmp_path_factory):
    dockerfile = """
FROM ubuntu:22.04
WORKDIR /src
RUN apt-get update && apt-get install -y build-essential
COPY ./test/crash_tester/ ./crash_tester/
COPY ./test/crasher_fork/ ./crasher_fork/
COPY ./test/init_no_reap/ ./init_no_reap/
RUN cd crash_tester && make
RUN cd crasher_fork && make
RUN cd init_no_reap && make
"""
    dockerfile_path = tmp_path_factory.mktemp("data") / "Dockerfile"
    dockerfile_path.write_text(dockerfile)

    return docker_build(
        "dd-inject-crash-tester-glibc",
        dockerfile_path,
        ".",
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )


def crash_tester_image(version):
    return f"""
FROM {version}

COPY --from=dd-inject-crash-tester-musl /src/crash_tester/crash_tester /usr/bin/crash_tester_musl
COPY --from=dd-inject-crash-tester-glibc /src/crash_tester/crash_tester /usr/bin/crash_tester_glibc

COPY --from=dd-inject-crash-tester-musl /src/crasher_fork/crasher_fork /usr/bin/crasher_fork_musl
COPY --from=dd-inject-crash-tester-glibc /src/crasher_fork/crasher_fork /usr/bin/crasher_fork_glibc

COPY --from=dd-inject-crash-tester-musl /src/init_no_reap/init_no_reap /usr/bin/init_no_reap_musl
COPY --from=dd-inject-crash-tester-glibc /src/init_no_reap/init_no_reap /usr/bin/init_no_reap_glibc
"""


@pytest.mark.parametrize(
    "library_dockerfile,libc,reexec",
    [
        (crash_tester_image("ubuntu:22.04"), "glibc", True),
        (crash_tester_image("alpine:3.18"), "musl", True),
        (crash_tester_image("ubuntu:22.04"), "glibc", False),
        (crash_tester_image("alpine:3.18"), "musl", False),
    ],
    ids=[
        "ubuntu:22.04-glibc",
        "alpine:3.18-musl",
        "ubuntu:22.04-glibc-no-reexec",
        "alpine:3.18-musl-no-reexec",
    ],
)
def test_crashtracker_injector_crash(
    build_library_image,
    libc,
    reexec,
    build_crash_tester_musl,
    build_crash_tester_glibc,
    test_agent,
):
    if libc == "musl":
        init = "init_no_reap_musl"
        cmd = "crasher_fork_musl"
    else:
        init = "init_no_reap_glibc"
        cmd = "crasher_fork_glibc"

    stdout, stderr = build_library_image.run(
        [
            init,
            "/bin/sh",
            "-c",
            f"DD_APM_INSTRUMENTATION_DEBUG=true {cmd} > /tmp/stdout.txt 2> /tmp/stderr.txt & "
            "sleep 2; "
            "echo 'Searching for zombie process...'; ps -eo pid,ppid,stat,args ; "
            "wait $!; echo EXIT_CODE: $?; "
            "cat /tmp/stdout.txt; cat /tmp/stderr.txt >&2",
        ],
        env={
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
            "DD_CRASHTRACKING_REEXEC": "1" if reexec else "0",
        },
    )

    assert "BROKEN fork!!!" in stderr

    if reexec:
        assert "EXIT_CODE: 0" in stdout
        assert "Hello from crasher_fork!!" in stderr
    else:
        assert "EXIT_CODE: 139" in stdout  # 139 = 128 + 11 (SIGSEGV)
        assert "Hello from crasher_fork!!" not in stderr

    assert "defunct" not in stdout  # No zombie process

    # No remaining processes still alive
    assert "crash_receiver" not in stdout
    assert "[crasher_fork_" not in stdout
    assert "[process]" not in stdout

    events = test_agent.wait_for_num_telemetry_event("generate-metrics", 1)
    assert "inject.crash" == events[0]["payload"]["series"][0]["metric"]
    assert "signal:SIGSEGV" == events[0]["payload"]["series"][0]["tags"][0]
    assert "stage:go_processor_inject" == events[0]["payload"]["series"][0]["tags"][1]

    events = test_agent.wait_for_num_telemetry_event("logs", 1)
    assert (
        "Injector crash tracker caught a signal"
        == events[0]["payload"]["logs"][0]["message"]
    )
    assert (
        "signal:SIGSEGV,stage:go_processor_inject"
        == events[0]["payload"]["logs"][0]["tags"]
    )
    assert (
        "go_processor_inject [/opt/datadog/apm/inject/launcher.preload.so +0x"
        in events[0]["payload"]["logs"][0]["stack_trace"]
    )
    assert (
        "init_datadog [/opt/datadog/apm/inject/launcher.preload.so +0x"
        in events[0]["payload"]["logs"][0]["stack_trace"]
    )

    events = test_agent.wait_for_num_telemetry_event("injection-metadata", 1)
    assert "injector" == events[0]["payload"]["component"]
    assert "error" == events[0]["payload"]["result"]
    assert "crash" == events[0]["payload"]["result_class"]
    assert cmd == events[0]["payload"]["command_line"]
    assert (
        "The process terminated due to signal 'SIGSEGV'"
        == events[0]["payload"]["result_reason"]
    )
    assert f"runtime ID: '{events[0]['payload']['runtime_id']}'" in stderr


@pytest.mark.parametrize(
    "library_dockerfile,libc",
    [
        (crash_tester_image("ubuntu:22.04"), "glibc"),
        (crash_tester_image("alpine:3.18"), "musl"),
    ],
    ids=["ubuntu:22.04-glibc", "alpine:3.18-musl"],
)
@pytest.mark.parametrize(
    "signal_name",
    ["SIGSEGV", "SIGABRT"],
)
@pytest.mark.parametrize(
    "handler_type",
    ["simple", "extended", "none"],
)
def test_crashtracker_app_crash(
    signal_name,
    libc,
    build_crash_tester_musl,
    build_crash_tester_glibc,
    build_library_image,
    handler_type,
):
    if libc == "musl":
        cmd = "crash_tester_musl"
    else:
        cmd = "crash_tester_glibc"

    stdout, stderr = build_library_image.run(
        [
            "sh",
            "-c",
            f"DD_APM_INSTRUMENTATION_DEBUG=true {cmd} {signal_name} {handler_type}; echo EXIT_CODE: $?",
        ],
        env={
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
        },
    )

    assert "crash tracker installed" in stderr
    assert "crash tracker uninstalled" in stderr

    assert "crash_tester signal handlers installed" in stdout

    if handler_type == "simple" or handler_type == "extended":
        assert (
            f"Signal {_get_signal_number(signal_name)} received ({handler_type})"
            in stdout
        )

    if signal_name == "SIGSEGV":
        assert "Segmentation fault" in stderr
        assert "EXIT_CODE: 139" in stdout  # 139 = 128 + 11 (SIGSEGV)
    elif signal_name == "SIGABRT":
        assert "Aborted" in stderr
        assert "EXIT_CODE: 134" in stdout  # 134 = 128 + 6 (SIGABRT)


def _get_signal_number(signal_name):
    """Returns the signal number to verify the output"""
    signal_numbers = {"SIGSEGV": 11, "SIGABRT": 6, "SIGBUS": 7}
    return signal_numbers.get(signal_name, 0)


@pytest.mark.parametrize(
    "base_image",
    [
        "ubuntu:22.04",
        "alpine:3.18",
    ],
)
def test_crashtracker_disabled(
    build_base,
):
    stdout, stderr = build_base.run(
        [
            "/bin/ls",
        ],
        env={
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_CRASHTRACKING_ENABLED": "false",
        },
    )

    assert "crash tracker installed" not in stderr

    assert "crash tracker is disabled, skipping" in stderr
    assert "crash tracker is not installed, skipping uninstall" in stderr


@pytest.mark.parametrize(
    "library_dockerfile,libc",
    [
        (crash_tester_image("ubuntu:22.04"), "glibc"),
        (crash_tester_image("alpine:3.18"), "musl"),
    ],
    ids=[
        "ubuntu:22.04-glibc",
        "alpine:3.18-musl",
    ],
)
def test_crashtracker_receiver_exceeds_timeout(
    build_library_image,
    libc,
    build_crash_tester_musl,
    build_crash_tester_glibc,
):
    if libc == "musl":
        init = "init_no_reap_musl"
        cmd = "crasher_fork_musl"
    else:
        init = "init_no_reap_glibc"
        cmd = "crasher_fork_glibc"

    stdout, stderr = build_library_image.run(
        [
            init,
            "/bin/sh",
            "-c",
            "cp /opt/datadog/apm/inject/process /opt/datadog/apm/inject/process.real; "
            "printf '#!/bin/sh\nif [ $1 = crash_'receiver' ]; then\nexec tail -f '/dev/null';\nelse\nexec /opt/datadog/apm/inject/process.real $@\nfi\n' > /opt/datadog/apm/inject/process ; chmod +x /opt/datadog/apm/inject/process; "
            f"DD_APM_INSTRUMENTATION_DEBUG=true {cmd} > /tmp/stdout.txt 2> /tmp/stderr.txt & "
            "sleep 2; "
            "echo 'Searching for zombie process...'; ps -eo pid,ppid,stat,args ; "
            "wait $!; echo EXIT_CODE: $?; "
            "cat /tmp/stdout.txt; cat /tmp/stderr.txt >&2",
        ],
        env={
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
            "DD_CRASHTRACKING_REEXEC": "0",
        },
    )

    assert "BROKEN fork!!!" in stderr
    assert "EXIT_CODE: 139" in stdout  # 139 = 128 + 11 (SIGSEGV)

    assert "defunct" not in stdout  # No zombie process

    # No remaining processes still alive
    assert "crash_receiver" not in stdout
    assert "tail -f /dev/null" not in stdout
    assert "[crasher_fork_" not in stdout
    assert "[process]" not in stdout
