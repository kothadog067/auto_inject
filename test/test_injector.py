import json
import platform
import re

from typing import Optional, List
from dataclasses import dataclass

import pytest

from .common import (
    DATADOG_INSTALLER_UBUNTU,
    oci_package_language,
    parse_docker_base_image,
    DOTNET_PRINT_ENV_BUILD,
    DOTNET_PRINT_ENV_COPY,
    RUBY_PRINT_ENV,
)
from .test_python import ubuntu_python_image


def metric(name, **kwargs):
    if kwargs is None:
        kwargs = {}
    kwargs["name"] = name
    return kwargs


def distribution(name, **kwargs):
    return metric(name, type="distribution", **kwargs)


def arch():
    return "arm64" if platform.machine() == "aarch64" else "amd64"


class DictIncludes:
    def __init__(self, d):
        assert isinstance(d, dict)
        self.d = d

    def __eq__(self, other):
        return isinstance(other, dict) and all(other[k] == self.d[k] for k in self.d)


class AnyStr:
    def __eq__(self, other):
        return isinstance(other, str)


class OneOf:
    def __init__(self, *args):
        self.args = args

    def __eq__(self, other):
        return other in self.args

    def __repr__(self):
        return f"OneOf{self.args}"


class RegexMatches:
    def __init__(self, pattern):
        self.pattern = pattern

    def __eq__(self, other):
        return re.match(self.pattern, other) is not None

    def __repr__(self):
        return f"RegexMatches({self.pattern})"


def _scrub_logs(s: str) -> str:
    s = re.sub('"ts":[0-9]+.[0-9]+', '"ts": TIMESTAMP', s)
    s = re.sub("main.go:[0-9]+", "main.go:NNN", s)
    s = re.sub("proc.go:[0-9]+", "proc.go:NNN", s)
    return s


@dataclass
class Payload(dict):
    series: List[dict[str, str]]


@dataclass
class TelemetryEvent(dict):
    application: dict[str, str]
    payload: Payload


def _get_logged_telemetry_event(logs: str) -> Optional[TelemetryEvent]:
    for line in logs.split("\n"):
        if "request json" in line:
            return json.loads(json.loads(line)["request"])
    return None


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
def test_disabled(build_base, shell):
    logs, stderr = build_base.run(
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
    assert "flag set, not injecting\n" in stderr
    assert "process" in logs


@pytest.mark.parametrize("shell", ["/bin/ash"])
@pytest.mark.parametrize(
    "base_image",
    [
        "busybox:1.36",
        "busybox:1.34",
    ],
)
def test_busybox_dynamic(build_base, shell):
    logs, stderr = build_base.run(
        [
            shell,
            "-c",
            "ls /opt/datadog/apm/inject/",
        ],
        env={
            "DD_INSTRUMENT_SERVICE_WITH_APM": "false",
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
        },
    )
    assert "flag set, not injecting\n" in stderr
    assert "process" in logs


@pytest.mark.parametrize("shell", ["/bin/ash"])
@pytest.mark.parametrize(
    "base_image",
    [
        "busybox:1.33",
        "busybox:1.36-glibc",
        "busybox:1.36-uclibc",
    ],
)
def test_busybox_static(build_base, shell):
    logs, _ = build_base.run(
        [
            shell,
            "-c",
            "ls /opt/datadog/apm/inject/",
        ],
        env={
            "DD_INSTRUMENT_SERVICE_WITH_APM": "false",
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
        },
    )
    assert "process" in logs


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_python_image("22.04")], ids=parse_docker_base_image
)
def test_shell_script_deny(build_library_image, library_dockerfile):
    _, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            """
            echo '#!/bin/bash
                python3 -c "import ddtrace"
            ' > ./kafka-cluster.sh
            chmod +x ./kafka-cluster.sh
            ./kafka-cluster.sh || true
        """,
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    assert '"reason":"shell script argument filename match"' in stderr
    expected_logs = re.sub(r"\[datadog_preload_hook\]", r"\[datadog_preload_hook\]\[\\d+\]", """[datadog_preload_hook] debug flag set, running injection
[datadog_preload_hook] disabled flag set, not injecting""")
    assert re.search(expected_logs, stderr)
    assert stderr.endswith(
        """Traceback (most recent call last):
  File "<string>", line 1, in <module>
ModuleNotFoundError: No module named 'ddtrace'
"""
    )


@pytest.mark.parametrize(
    "base_image_dockerfile",
    ["RUN apt-get update && apt-get install -y ksh\n"],
    ids=["base"],
)
def test_abort_if_ksh_detected(build_base):
    """
    ksh triggers a crash because it overloads setenv.
    Abort if it's detected.
    """
    stdout, stderr = build_base.run(
        [
            "ksh",
            "-c",
            "pwd",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    assert "unsafe executable detected: ksh" in stderr
    assert "injection is unsafe, aborting" in stderr
    assert stdout == "/\n"


def test_no_process_binary(build_base):
    """
    When the process binary does not exist
        Then the hook should not break the application
    """
    logs, _ = build_base.run(
        [
            "/bin/bash",
            "-c",
            "rm /opt/datadog/apm/inject/process && ls /opt/datadog/apm/inject/",
        ],
    )
    assert logs == "launcher.preload.so\n"


def test_bad_process_binary(build_base):
    """
    When the process binary does not exist
        Then the hook should not break the application
    """
    logs, _ = build_base.run(
        [
            "/bin/bash",
            "-c",
            "rm /opt/datadog/apm/inject/process && touch /opt/datadog/apm/inject/process && ls /opt/datadog/apm/inject/",
        ],
    )
    assert logs == "launcher.preload.so\nprocess\n"


@pytest.mark.parametrize(
    "base_image_dockerfile",
    ["RUN apt-get update && apt-get install -y binutils\n"],
    ids=["base"],
)
def test_restrict_exported_symbols(build_base):
    """
    Enforce that we don't export unwanted symbols
    """
    logs, _ = build_base.run(
        [
            "/bin/bash",
            "-c",
            "nm -D /opt/datadog/apm/inject/launcher.preload.so  | grep -E ' (A|B|D|G|R|S|T|V|W) ' | awk '{print $3}' | sed 's/@.*//' | sort",
        ],
    )
    symbols = set(logs.strip(" ").splitlines())

    expected_symbols = set(
        [
            "__bss_end__",
            "__bss_start",
            "__bss_start__",
            "__end__",
            "_bss_end__",
            "_edata",
            "_end",
            "_fini",
            "_init",
        ]
    )
    assert symbols.issubset(expected_symbols)


def test_arguments_envs(build_base):
    logs, _ = build_base.run(
        [
            "/bin/bash",
            "-c",
            "ENV=☠️ ls /opt/datadog/apm/inject/process",
        ],
    )
    assert logs == "/opt/datadog/apm/inject/process\n"


def alpine_image_gcc(alpine_version):
    return f"FROM alpine:{alpine_version}"


@pytest.mark.parametrize(
    "library_dockerfile", [alpine_image_gcc("3.14")], ids=parse_docker_base_image
)
def test_musl_disabled(build_library_image):
    logs, stderr = build_library_image.run(
        [
            "/bin/sh",
            "-c",
            "ls",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_INSTRUMENT_SERVICE_WITH_APM": "false",
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
        },
    )
    assert (
        logs
        == "bin\ndev\netc\nhome\nlib\nmedia\nmnt\nopt\nproc\nroot\nrun\nsbin\nsrv\nsys\ntmp\nusr\nvar\n"
    )
    assert "flag set, not injecting\n" in stderr


def ubuntu_no_library_installed():
    return """
FROM ubuntu:22.04
RUN apt-get update && apt-get install -y python3 default-jre
"""


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_no_library_installed()], ids=parse_docker_base_image
)
@pytest.mark.parametrize(
    "test",
    [
        ("python3 -c 'print(\"hello\")'", "python"),
        ("java -verbose:class || true", "jvm"),
    ],
    ids=lambda test: test[1],
)
def test_no_installation(build_library_image, library_dockerfile, test):
    """
    Ensure that when the library is not installed the application does not break and telemetry is sent
    """
    command, lang_tag = test
    _, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            command,
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    assert "no language support found" in stderr

    event = _get_logged_telemetry_event(stderr)
    assert event is not None
    assert event["application"]["language_name"] == lang_tag, event["application"]
    assert event["payload"]["series"][0]["metric"] == "inject.skip"
    assert event["payload"]["series"][0]["tags"] == [
        "reason:library_not_installed",
        "injector_version:unknown",
        "platform:host",
    ]


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_no_library_installed()], ids=parse_docker_base_image
)
def test_process_telemetry_disabled(build_library_image, library_dockerfile):
    """
    Ensure that when the telemetry is disabled, the process does not send telemetry
    """
    _, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "python3 --version",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_INSTRUMENTATION_TELEMETRY_ENABLED": "false",
        },
    )
    assert "telemetry is disabled by environment variable DD_INSTRUMENTATION_TELEMETRY_ENABLED" in stderr


def ubuntu_config_image():
    """
    Create an image with a bunch of phony executables that look like user applications but really just
    run env and return.
    """
    return f"""
FROM dd-inject-print-env AS print-env
{DOTNET_PRINT_ENV_BUILD}

FROM ubuntu:22.04
RUN apt-get update && apt-get install -y curl

{DOTNET_PRINT_ENV_COPY}
{RUBY_PRINT_ENV}
{DATADOG_INSTALLER_UBUNTU}

{oci_package_language("apm-library-dotnet-package", "3.9.1-1")}
{oci_package_language("apm-library-ruby-package", "2.3.0")}

COPY --from=print-env /src/print_env /usr/bin/mvn
COPY --from=print-env /src/print_env /usr/bin/print-env

RUN mkdir -p /opt/datadog-packages/datadog-apm-inject

# Temporary fix because PHP has no Debian package
RUN mkdir -p /opt/datadog-packages/datadog-apm-library-php/stable \
    && touch /opt/datadog-packages/datadog-apm-library-php/stable/version

"""


LIBRARY_DEFAULT_ENVS = [
    "DD_TAGS=_dd.injection.mode:host",
    "DD_TELEMETRY_FORWARDER_PATH=/opt/datadog/apm/inject/process",
]


# Opt for explicit ignoring of certain envs so that we can do an exact match on the envs
# This avoids accidentally injecting an env that we didn't expect.
def _ignore_envs(e):
    for name in [
        "HOSTNAME=",
        "PATH=",
        "HOME=",
        "PWD=",
        "SHLVL=",
        "_=",
        "DD_INSTRUMENT_SERVICE_WITH_APM=",
        "DD_APM_RECEIVER_SOCKET=",
    ]:
        if e.startswith(name):
            return True
    return False


@pytest.mark.parametrize("library_dockerfile", [ubuntu_config_image()], ids=["ubuntu"])
@pytest.mark.parametrize(
    "test",
    [
        {
            "name": "dotnet_default_config",
            "cmd": "dotnet-printenv",
            "expected_env": LIBRARY_DEFAULT_ENVS
            + [
                "CORECLR_ENABLE_PROFILING=1",
                "CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
                "CORECLR_PROFILER_PATH=/opt/datadog-packages/datadog-apm-library-dotnet/3.9.1/Datadog.Trace.ClrProfiler.Native.so",
                "DD_DOTNET_TRACER_HOME=/opt/datadog-packages/datadog-apm-library-dotnet/3.9.1",
                "LD_PRELOAD=/opt/datadog-packages/datadog-apm-library-dotnet/3.9.1/continuousprofiler/Datadog.Linux.ApiWrapper.x64.so",
                "DD_INJECTION_ENABLED=tracer",
            ]
            + [  # crash tracking variables
                "COMPlus_DbgEnableMiniDump=1",
                "COMPlus_DbgMiniDumpName=datadog_crashtracking",
                "DOTNET_DbgEnableMiniDump=1",
                "DOTNET_DbgMiniDumpName=datadog_crashtracking",
                "DD_INTERNAL_CRASHTRACKING_PASSTHROUGH=0",
            ],
            "expected_apm_metrics": [
                metric(
                    "inject.success",
                    tags=[
                        "language_name:dotnet",
                        "injector_version:unknown",
                        "platform:host",
                    ],
                ),
            ],
        },
        {
            "name": "ruby_default_config",
            "cmd": "ruby /usr/local/bin/ruby-printenv",
            "expected_env": LIBRARY_DEFAULT_ENVS
            + [
                "RUBYOPT=-r/opt/datadog-packages/datadog-apm-library-ruby/2.3.0/auto_inject",
                "DD_INJECTION_ENABLED=tracer",
                "DD_TRACE_SKIP_LIB_INJECTION=true",  # this is set by the ruby tracer
            ],
            "expected_apm_metrics": [
                metric(
                    "inject.success",
                    tags=[
                        "language_name:ruby",
                        "injector_version:unknown",
                        "platform:host",
                    ],
                ),
            ],
        },
        {
            "name": "mvn_not_instrumented",
            "cmd": "mvn",
            "expected_env": [],
        },
        {
            "name": "deny_list_builtin",
            "cmd": "env",
            "expected_env": [],
            # No metrics expected since this is a builtin ignore so we don't emit metrics for perf.
            "expected_apm_metrics": [],
        },
        {
            "name": "language_detection_match_ruby",
            "cmd": "ruby /usr/local/bin/ruby-printenv",
            "input_env": [
                "DD_INSTRUMENTATION_LANGUAGES_DETECTED=ruby",
                "DD_INSTRUMENTATION_LANGUAGE_DETECTION_INJECTION_ENABLED=true",
                "DD_INJECT_SENDER_TYPE=k8s",
            ],
            "skip_env_check": True,
            "expected_apm_metrics": [
                metric("inject.success"),
                metric("inject.latency.baseline", omitted=True),
                metric(
                    "inject.language_detection",
                    tags=[
                        "agent_detected_language:ruby",
                        "language_name:ruby",
                        "platform:k8s",
                        "agent_language_detection_injection_enabled:true",
                    ],
                ),
            ],
        },
        {
            "name": "language_detection_mismatch_ruby",
            "cmd": "ruby /usr/local/bin/ruby-printenv",
            "input_env": [
                "DD_INSTRUMENTATION_LANGUAGES_DETECTED=java",
                "DD_INSTRUMENTATION_LANGUAGE_DETECTION_INJECTION_ENABLED=false",
                "DD_INJECT_SENDER_TYPE=k8s",
            ],
            "skip_env_check": True,
            "expected_apm_metrics": [
                metric("inject.success"),
                metric("inject.latency.baseline", omitted=True),
                metric(
                    "inject.language_detection",
                    tags=[
                        "agent_detected_language:jvm",  # N.B. this includes name re-mapping
                        "language_name:ruby",
                        "platform:k8s",
                        "agent_language_detection_injection_enabled:false",
                    ],
                ),
            ],
        },
        {
            "name": "language_detection_mismatch_ruby_injection_enabled",
            "cmd": "ruby /usr/local/bin/ruby-printenv",
            "input_env": [
                "DD_INSTRUMENTATION_LANGUAGES_DETECTED=js",
                "DD_INSTRUMENTATION_LANGUAGE_DETECTION_INJECTION_ENABLED=true",
                "DD_INJECT_SENDER_TYPE=k8s",
            ],
            "skip_env_check": True,
            "expected_apm_metrics": [
                metric("inject.success"),
                metric("inject.latency.baseline", omitted=True),
                metric(
                    "inject.language_detection",
                    tags=[
                        "agent_detected_language:nodejs",  # N.B. this includes name re-mapping
                        "language_name:ruby",
                        "platform:k8s",
                        "agent_language_detection_injection_enabled:true",
                    ],
                ),
            ],
        },
        {
            "name": "language_detection_invalid_input",
            "cmd": "ruby /usr/local/bin/ruby-printenv",
            "input_env": [
                "DD_INSTRUMENTATION_LANGUAGES_DETECTED=banana",
                "DD_INSTRUMENTATION_LANGUAGE_DETECTION_INJECTION_ENABLED=true",
                "DD_INJECT_SENDER_TYPE=k8s",
            ],
            "skip_env_check": True,
            "expected_apm_metrics": [
                metric("inject.success"),
                metric("inject.language_detection", omitted=True),
            ],
        },
    ],
    ids=lambda test: test["name"],
)
def test_injection(
    build_library_image,
    test,
    assert_apm_telemetry,
):
    # Run the command and capture the output
    env = test.get("input_env", [])
    logs, _ = build_library_image.run(["bash", "-c", test["cmd"]], env=env)
    logs = logs.strip()

    # Sort the envs to make the diff more stable and easier to read
    if not test.get("skip_env_check", False):
        actual_envs = sorted([e for e in logs.split("\n") if not _ignore_envs(e)])
        expected_envs = sorted([e for e in test.get("expected_env", [])])
        assert actual_envs == expected_envs

    if "expected_apm_metrics" in test:
        assert_apm_telemetry(test["expected_apm_metrics"])


def memfd_test_image(image, lang):
    language_package = oci_package_language(f"apm-library-{lang}-package", "latest")
    return f"""
    FROM {image}

    {DATADOG_INSTALLER_UBUNTU}
    {language_package}

    ENV MEMFD_LANGUAGE_DETECT_FILENAME "/memfd:dd_language_detected"

    WORKDIR /test_case
    COPY ./test/scripts/memfd_check.* .
    """


@pytest.mark.parametrize(
    "library_dockerfile,cmd,expected",
    [
        (memfd_test_image("node:22", "js"), "node memfd_check.js", "nodejs"),
        (memfd_test_image("php:7", "php"), "php memfd_check.php", "php"),
        (memfd_test_image("ruby:3", "ruby"), "ruby memfd_check.rb", "ruby"),
        (memfd_test_image("python:3", "python"), "python3 memfd_check.py", "python"),
        # N.B. java will output lots of warnings about stuff being wired up and we don't care,
        # but we want to see compile errors.
        (
            memfd_test_image("openjdk:23-slim-bullseye", "java"),
            "javac memfd_check.java && java -cp . memfd_check 2>/dev/null",
            "jvm",
        ),
    ],
    ids=["node", "php", "ruby", "python", "java"],
)
def test_memfd_file_written(build_library_image, cmd, expected):
    logs, stderr = build_library_image.run(["bash", "-c", cmd])
    assert stderr == ""
    assert logs.strip() == expected


@pytest.mark.parametrize("library_dockerfile", [ubuntu_config_image()], ids=["ubuntu"])
@pytest.mark.parametrize(
    "test_env",
    ["abcd", "אבּגּדשׁשׂ", "日本語", "with a space"],
)
def test_utf8_handling(build_library_image, test_env):
    """
    Test that non ascii values are correctly handled
    """
    logs, _ = build_library_image.run(
        [
            "/bin/bash",
            "-c",
            f"""
            mkdir -p /etc/datadog-agent/inject
            echo "additional_environment_variables:\n  - key: DD_TEST\n    value: {test_env}" > /etc/datadog-agent/inject/tracer.yaml
            ruby /usr/local/bin/ruby-printenv
            """,
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    logs = _scrub_logs(logs.strip()).split("\n")
    res_envs = [env for env in logs if env.startswith("DD_TEST=")]
    assert (
        len(res_envs) == 1
    ), f"Expected to find exactly one DD_TEST env, debug logs: {logs}"
    assert res_envs[0] == f"DD_TEST={test_env}"


def ubuntu_djm_config():
    second_cfg = """---
version: 1
additional_environment_variables:
  - key: DD_INTEGRATIONS_ENABLED
    value: false
  - key: DD_INTEGRATION_SPARK_ENABLED
    value: true
  - key: DD_TRACE_AGENT_URL
    value: http://localhost:8126
  - key: DD_TRACE_EXPERIMENTAL_LONG_RUNNING_ENABLED
    value: true""".replace("\n", "\\n")
    return f"""
FROM dd-inject-print-env AS print-env
FROM ubuntu:22.04
RUN apt-get update && apt-get install -y curl
{DATADOG_INSTALLER_UBUNTU}
RUN apt search datadog-apm
{oci_package_language("apm-library-java-package", "1.35.0")}

RUN mkdir -p /etc/datadog-agent/inject
RUN echo "{second_cfg}" > /etc/datadog-agent/inject/tracer.yaml

COPY --from=print-env /src/print_env /usr/bin/java
"""


def output_injection_image():
    return f"""
    FROM dd-inject-print-env AS print-env
    FROM ubuntu:22.04
    RUN apt-get update && apt-get install -y curl
    {DATADOG_INSTALLER_UBUNTU}
    {oci_package_language("apm-library-python-package", "latest")}

    COPY test/fake-injector-files/. /fake-injector-files

    COPY --from=print-env /src/print_env /usr/bin/python
    COPY --from=print-env /src/fake_injector fake_injector
    """


# id: name of the example file in fake-injector-files
# output: is what was used to create the file
@pytest.mark.parametrize(
    "library_dockerfile", [output_injection_image()], ids=["ubuntu"]
)
@pytest.mark.parametrize(
    "test",
    [
        {
            "id": "empty_response",
            "output": b"",
            "logs": """[datadog_preload_hook] done waiting!
[datadog_preload_hook] go process exit status: 0
.*
[datadog_preload_hook] error while setting envs
[datadog_preload_hook] out of bound buffer slice
""",
        },
        {
            "id": "truncated_response",
            "output": b"\0",
            "logs": """[datadog_preload_hook] done waiting!
[datadog_preload_hook] go process exit status: 0
.*
[datadog_preload_hook] error while setting envs
[datadog_preload_hook] out of bound buffer slice
""",
        },
        {
            "id": "zero_length_response",
            "output": b"\0\0\0\0\0\0\0\0",
            "logs": """[datadog_preload_hook] done waiting!
""",
        },
        {
            "id": "missing_env_value",
            "output": b"\0\0\0\0\0\0\0\1\0\0\0\0\0\0\0\1\0",
            "logs": """[datadog_preload_hook] done waiting!
[datadog_preload_hook] go process exit status: 0
.*
[datadog_preload_hook] error while setting envs
[datadog_preload_hook] out of bound buffer slice
""",
        },
        {
            "id": "non_zero_terminated_string",
            "output": b"\0\0\0\0\0\0\0\1\0\0\0\0\0\0\0\2ab",
            "logs": """[datadog_preload_hook] done waiting!
[datadog_preload_hook] go process exit status: 0
.*
[datadog_preload_hook] error while setting envs
[datadog_preload_hook] tried to deserialize invalid string not null-terminated
""",
        },
        {
            "id": "truncated_string",
            "output": b"\0\0\0\0\0\0\0\1\0\0\0\0\0\0\0\25ab",
            "logs": """[datadog_preload_hook] done waiting!
[datadog_preload_hook] go process exit status: 0
.*
[datadog_preload_hook] error while setting envs
[datadog_preload_hook] out of bound buffer slice
""",
        },
        {
            "id": "successful_set",
            "output": b"\0\0\0\0\0\0\0\1\0\0\0\0\0\0\0\2A\0\0\0\0\0\0\0\0\2B\0",
            "logs": """[datadog_preload_hook] done waiting!
""",
            "envs": ["A=B"],
        },
        {
            "id": "file_under_64kb",
            "output": b"\0\0\0\0\0\0\0\1\0\0\0\0\0\0\0\2A\0"
            + (60_000 + 1).to_bytes(8, "big")
            + bytes((ord(c) for _ in range(20_000) for c in "ABC"))
            + b"\0",
            "logs": """[datadog_preload_hook] done waiting!
""",
            "envs": ["A=" + "ABC" * 20_000],
        },
        {
            "id": "file_over_64kb",
            "output": b"\0\0\0\0\0\0\0\1\0\0\0\0\0\0\0\2A\0"
            + (200_000).to_bytes(8, "big")
            + bytes(200_000 + 1),
            "logs": """[datadog_preload_hook] done waiting!
[datadog_preload_hook] inject process killed by signal 13
.*
[datadog_preload_hook] error while running inject process
[datadog_preload_hook] inject process killed by signal
""",
        },
    ],
    ids=lambda t: t["id"],
)
def test_injection_output_parsing(
    build_print_env, library_dockerfile, test, build_library_image
):
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            """
            cp fake_injector /opt/datadog/apm/inject/process
            python
            """,
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "_DD_FAKE_INJECTOR_OUTPUT_FILE": f"/fake-injector-files/{test['id']}",
        },
        volumes=[],
    )
    # accomodate the pid in the logs
    expected_logs = re.sub(r"\[datadog_preload_hook\]", r"\[datadog_preload_hook\]\[\\d+\]", test["logs"])
    assert re.search(expected_logs, stderr, re.DOTALL)
    if "envs" in test:
        for e in test["envs"]:
            assert e in stdout


def ubuntu_requirements_image(requirements_json):
    """ """
    return f"""
FROM ubuntu:22.04
{DATADOG_INSTALLER_UBUNTU}
RUN apt-get update && apt-get install -y python3
{oci_package_language("apm-library-python-package", "2.20.0")}

RUN echo 'import os; [print(k + "=" + v) for k, v in os.environ.items()]' > /app

RUN echo '{requirements_json}' > /opt/datadog-packages/datadog-apm-library-python/stable/requirements.json
"""


@pytest.mark.parametrize(
    "library_dockerfile",
    [
        ubuntu_requirements_image(""),
        ubuntu_requirements_image("{"),
        ubuntu_requirements_image("}"),
        ubuntu_requirements_image("{}"),
        ubuntu_requirements_image("""{ "version": "not a number" }"""),
    ],
    ids=[
        "",
        "{",
        "}",
        "{}",
        """{ "version": "not a number" }""",
    ],
)
@pytest.mark.parametrize(
    "test",
    [
        {
            "name": "python_default_config",
            "cmd": "python3 /app",
            "success": True,
        },
    ],
    ids=lambda test: test["name"],
)
def test_library_requirements_invalid_json(
    library_dockerfile, build_library_image, test, assert_apm_telemetry
):
    """
    When the requirements.json file is invalid
        Then the program should be instrumented or ignored as normal
    """
    # Configure the test for the test agent
    env = test.get("input_env", [])
    env += ["DD_APM_RECEIVER_SOCKET=/var/run/datadog/apm.socket"]

    # Build the test command. If config files are specified write those out before running the test command.
    test_cmd = test["cmd"]
    cmd = test_cmd.split(" ")

    # Run the command and capture the output
    out, _ = build_library_image.run(cmd, env=env)
    out = out.strip()

    assert_apm_telemetry(
        [
            metric(
                "inject.success",
                tags=[
                    "language_name:python",
                    "injector_version:unknown",
                    "platform:host",
                ],
            ),
        ]
    )


def requirements_json(glibc_support=True, glibc_version="2.17.0", deny=None):
    valid_json = """{
  "version": 1,
  "native_deps": {
    "glibc": [
      {
        "arch": "x64",
        "supported": true,
        "description": "From centOS 7",
        "min": "2.17.0"
      },
      {
        "arch": "arm64",
        "supported": true,
        "description": "From centOS 7",
        "min": "2.17.0"
      }
    ],
    "musl": [
      {
        "arch": "x64",
        "supported": true
      },
      {
        "arch": "arm64",
        "supported": true
      }
    ]
  },
  "deny": []
}
"""
    loaded_json = json.loads(valid_json)
    for dep in loaded_json["native_deps"]["glibc"]:
        dep["supported"] = glibc_support
        if glibc_version:
            dep["min"] = glibc_version
        else:
            dep["min"] = None

    if deny:
        loaded_json["deny"].append(json.loads(deny))
    return json.dumps(loaded_json)


@pytest.mark.parametrize(
    "library_dockerfile, is_host_deny",
    [
        (ubuntu_requirements_image(requirements_json(glibc_support=False)), True),
        (ubuntu_requirements_image(requirements_json(glibc_version="2.45")), True),
        (
            ubuntu_requirements_image(
                requirements_json(
                    deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": ["**/python*"],
      "args": [],
      "envars": null
    }"""
                )
            ),
            False,
        ),
        (
            ubuntu_requirements_image(
                requirements_json(
                    deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": ["/usr/bin/python*"],
      "args": [],
      "envars": null
    }"""
                )
            ),
            False,
        ),
        (
            ubuntu_requirements_image(
                requirements_json(
                    deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": [],
      "args": [{"args": ["app"],"position": null}],
      "envars": null
    }"""
                )
            ),
            False,
        ),
        (
            ubuntu_requirements_image(
                requirements_json(
                    deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": [],
      "args": [{"args": ["a?p"],"position": null}],
      "envars": null
    }"""
                )
            ),
            False,
        ),
        (
            ubuntu_requirements_image(
                requirements_json(
                    deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": [],
      "args": [{"args": ["app"],"position": 1}],
      "envars": null
    }"""
                )
            ),
            False,
        ),
        (
            ubuntu_requirements_image(
                requirements_json(
                    deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": [],
      "args": [{"args": ["app"],"position": -1}],
      "envars": null
    }"""
                )
            ),
            False,
        ),
        (
            ubuntu_requirements_image(
                requirements_json(
                    deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": [],
      "args": [],
      "envars": { "DUMMY_VAR": null }
    }"""
                )
            ),
            False,
        ),
        (
            ubuntu_requirements_image(
                requirements_json(
                    deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": [],
      "args": [],
      "envars": { "DUMMY_*": null }
    }"""
                )
            ),
            False,
        ),
        (
            ubuntu_requirements_image(
                requirements_json(
                    deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": [],
      "args": [],
      "envars": { "DUMMY_VAR": "1" }
    }"""
                )
            ),
            False,
        ),
        (
            ubuntu_requirements_image(
                requirements_json(
                    deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": [],
      "args": [],
      "envars": { "DUMMY_*": "1" }
    }"""
                )
            ),
            False,
        ),
    ],
    ids=[
        "glibc_not_supported",
        "requires_higher_glibc_version",
        "deny_filepath",
        "deny_exact_filepath",
        "deny_args_any",
        "deny_args_glob",
        "deny_args_exact_position",
        "deny_args_exact_position_reverse",
        "deny_env_any",
        "deny_env_glob_any",
        "deny_env_specific",
        "deny_env_glob_specific",
    ],
)
@pytest.mark.parametrize(
    "override_skip", [True, False], ids=["override", "no_override"]
)
def test_library_requirements_valid_json_skips_injection(
    library_dockerfile,
    is_host_deny,
    override_skip,
    build_library_image,
    assert_apm_telemetry,
):
    """
    When the requirements.json file is invalid
        Then the program should be instrumented or ignored as normal
    """
    # Configure the test for the test agent
    env = ["DD_APM_RECEIVER_SOCKET=/var/run/datadog/apm.socket", "DUMMY_VAR=1"]
    cmd = ["python3", "app"]

    if override_skip:
        env.append("DD_INJECT_FORCE=1")

    print("Using library dockerfile:")
    print(library_dockerfile)

    # Run the command and capture the output
    logs, stderr = build_library_image.run(cmd, env=env)
    assert stderr == ""

    # Sort the envs to make the diff more stable and easier to read
    actual_envs = sorted([e for e in logs.strip().split("\n") if not _ignore_envs(e)])

    if is_host_deny:
        reason = "unsupported_host_architecture_combination"
        rule = "glibc_version_not_supported"
    else:
        reason = "unsupported_command_env_argument"
        rule = "deny_rule"

    if override_skip and not is_host_deny:
        # Should have injected
        assert_apm_telemetry(
            [
                metric(
                    "inject.success",
                    tags=[
                        "language_name:python",
                        "injector_version:unknown",
                        "platform:host",
                        "injection_forced:true",
                        "reason:" + reason,
                        "rule:" + rule,
                    ],
                ),
            ]
        )
    else:
        # Should not have injected
        expected_envs = ["DUMMY_VAR=1", "LC_CTYPE=C.UTF-8"]
        if override_skip:
            expected_envs.append("DD_INJECT_FORCE=1")

        expected_envs = sorted(expected_envs)

        assert actual_envs == expected_envs

        assert_apm_telemetry(
            [
                metric(
                    "inject.skip",
                    tags=[
                        "language_name:python",
                        "injector_version:unknown",
                        "platform:host",
                        "reason:" + reason,
                        "rule:" + rule,
                    ],
                ),
            ]
        )


unsent_latency_metrics_and_success = [
    metric("inject.success"),
    metric("inject.latency.init_container", omitted=True),
]


def image_with_timing_data(inject_start_time="", read_only=False, **kwargs):
    img = ubuntu_config_image()
    containers = kwargs
    if containers is None:
        containers = {}

    inject_dir = "/opt/datadog-packages/datadog-apm-inject"
    return img + "\n".join(
        [
            "RUN useradd caller",
            "ENV DD_INJECT_SENDER_TYPE=k8s",
            "ENV DD_INJECT_START_TIME=" + inject_start_time,
            f"RUN mkdir -p {inject_dir}",
        ]
        + [
            f"RUN echo {v} > {inject_dir}/c-init-time.{k}"
            for (k, v) in containers.items()
        ]
        + [
            f"RUN chmod a=r -R {inject_dir} && chmod a=rx {inject_dir}"
            if read_only
            else ""
        ]
    )


@pytest.mark.parametrize(
    "test,library_dockerfile",
    [
        (
            {
                "name": "injector-only",
                "expected_apm_metrics": [
                    metric("inject.success"),
                    distribution(
                        "inject.latency.init_container",
                        values=[1000],
                        tags=["container_name:init_apm_inject"],
                    ),
                ],
            },
            image_with_timing_data("1733514974", init_apm_inject="1733514975"),
        ),
        (
            {
                "name": "injector-metrics-already-sent",
                "cmd": [
                    "bash",
                    "-c",
                    "echo 1 > /opt/datadog-packages/datadog-apm-inject/inject-latency-sent; ruby app.rb",
                ],
                "expected_apm_metrics": unsent_latency_metrics_and_success,
            },
            image_with_timing_data("1733514974", init_apm_inject="1733514975"),
        ),
        (
            {
                "name": "injector-metrics-file-locked",
                "cmd": [
                    "bash",
                    "-c",
                    "(flock -x 200; ruby app.rb) 200>/opt/datadog-packages/datadog-apm-inject/inject-latency-sent",
                ],
                "expected_apm_metrics": unsent_latency_metrics_and_success,
            },
            image_with_timing_data("1733514974", init_apm_inject="1733514975"),
        ),
        (
            {
                "name": "injector-metrics-ro-volume",
                "cmd": ["su", "-c", "ruby app.rb", "-m", "caller"],
                # eventually we will flip this default behavior depending
                # on if the RW filesystem has enough coverage in usage.
                # "expected_apm_metrics": unsent_latency_metrics_and_success,
                "expected_apm_metrics": [
                    metric("inject.success"),
                    distribution(
                        "inject.latency.init_container",
                        values=[1000],
                        tags=["container_name:init_apm_inject"],
                    ),
                ],
            },
            image_with_timing_data(
                "1733514974", read_only=True, init_apm_inject="1733514975"
            ),
        ),
        (
            {
                "name": "injector-and-ruby",
                "expected_apm_metrics": [
                    metric("inject.success"),
                    distribution(
                        "inject.latency.init_container",
                        values=[1000],
                        tags=[
                            "platform:k8s",
                            "container_name:init_apm_inject",
                        ],
                    ),
                    distribution(
                        "inject.latency.init_container",
                        values=[1000],
                        series_at_idx=1,
                        tags=[
                            "platform:k8s",
                            "container_name:init_ruby",
                        ],
                    ),
                ],
            },
            image_with_timing_data(
                "1733514974", init_apm_inject="1733514975", init_ruby="1733514976"
            ),
        ),
        (
            {
                "name": "malformed-times",
                "expected_apm_metrics": unsent_latency_metrics_and_success,
            },
            image_with_timing_data(
                "1733514974", init_apm_inject="abcdefg", init_ruby="abcdefg"
            ),
        ),
        (
            {
                "name": "missing-env",
                "expected_apm_metrics": unsent_latency_metrics_and_success,
            },
            image_with_timing_data(init_apm_inject="abcdeft"),
        ),
    ],
    ids=lambda x: "image" if isinstance(x, str) else x["name"],
)
def test_pod_startup_time_metrics(
    test,
    build_library_image,
    assert_apm_telemetry,
):
    cmd = test.get("cmd", ["bash", "-c", "ruby app.rb"])
    _, _ = build_library_image.run(cmd)
    assert_apm_telemetry(test["expected_apm_metrics"])


@pytest.mark.parametrize(
    "library_dockerfile",
    [
        ubuntu_requirements_image(requirements_json()),
        ubuntu_requirements_image(requirements_json(glibc_version="2.17")),
        ubuntu_requirements_image(requirements_json(glibc_version="")),
        ubuntu_requirements_image(
            requirements_json(
                deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": ["**/something-else"],
      "args": [],
      "envars": null
    }"""
            )
        ),
        ubuntu_requirements_image(
            requirements_json(
                deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": ["python3"],
      "args": [],
      "envars": null
    }"""
            )
        ),
        ubuntu_requirements_image(
            requirements_json(
                deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": [],
      "args": [{"args": ["a"],"position": null}],
      "envars": null
    }"""
            )
        ),
        ubuntu_requirements_image(
            requirements_json(
                deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": [],
      "args": [{"args": ["app"],"position": 0}],
      "envars": null
    }"""
            )
        ),
        ubuntu_requirements_image(
            requirements_json(
                deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": [],
      "args": [{"args": ["app"],"position": -2}],
      "envars": null
    }"""
            )
        ),
        ubuntu_requirements_image(
            requirements_json(
                deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": [],
      "args": [],
      "envars": { "OTHER_VAR": null }
    }"""
            )
        ),
        ubuntu_requirements_image(
            requirements_json(
                deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": [],
      "args": [],
      "envars": { "DUMMY_?": null }
    }"""
            )
        ),
        ubuntu_requirements_image(
            requirements_json(
                deny="""{
      "id": "deny_rule",
      "os": null,
      "cmds": [],
      "args": [],
      "envars": { "DUMMY_VAR": "2" }
    }"""
            )
        ),
    ],
    ids=[
        "default_requirements",
        "satisfied_glibc_requirement",
        "no_minimum_glibc_requirement",
        "deny_filepath_not_match",
        "deny_exact_filepath_not_match",
        "deny_args_any_not_match",
        "deny_args_exact_position_not_match",
        "deny_args_exact_position_reverse",
        "deny_env_any_not_match",
        "deny_env_glob_any_not_match",
        "deny_env_specific_not_match",
    ],
)
def test_library_requirements_valid_json_allows_injection(
    library_dockerfile, build_library_image, assert_apm_telemetry
):
    """
    When the requirements.json file is invalid
        Then the program should be instrumented or ignored as normal
    """
    # Configure the test for the test agent
    env = ["DUMMY_VAR=1"]
    cmd = ["python3", "app"]

    # Run the command
    build_library_image.run(cmd, env=env)

    # Should have injected
    assert_apm_telemetry(
        [
            metric(
                "inject.success",
                tags=[
                    "language_name:python",
                    "injector_version:unknown",
                    "platform:host",
                ],
            ),
        ]
    )


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_python_image("22.04")], ids=parse_docker_base_image
)
@pytest.mark.parametrize(
    "test",
    [
        {"name": "none", "policies": None, "injection": True},
        {"name": "empty", "policies": "version: 1", "injection": True},
        {
            "name": "default_deny",
            "policies": """
version: 1
instrument_default_supported_processes: false
""",
            "injection": False,
        },
        {
            "name": "default_deny_inject",
            "policies": """
version: 1
instrument_default_supported_processes: false
instrument:
- command_line: ["python3", "-c"]
  match: prefix
""",
            "injection": True,
        },
    ],
    ids=lambda test: test["name"],
)
def test_configurable_policies(
    build_library_image,
    library_dockerfile,
    test,
):
    logs: str
    stderr: str

    cmd = (
        """
mkdir -p /etc/datadog-agent/inject
"""
        + (
            f"echo '{test['policies']}' > /etc/datadog-agent/inject/policies.yaml\n"
            "/opt/datadog/apm/inject/process apply-config\n"
            if test["policies"] is not None
            else ""
        )
        + "python3 -c 'import ddtrace; print(ddtrace)'"
    )

    logs, stderr = build_library_image.run(
        [
            "bash",
            "-e",
            "-c",
            cmd,
        ],
        env={
            # "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    print(cmd, logs, stderr, sep="\n")
    if test["injection"]:
        assert logs.startswith("<module 'ddtrace' from")
    else:
        assert stderr.endswith("""Traceback (most recent call last):
  File "<string>", line 1, in <module>
ModuleNotFoundError: No module named 'ddtrace'
""")


@pytest.mark.parametrize(
    "base_image",
    [
        "ubuntu:20.04",
    ],
)
def test_preload_telemetry_processor_timeout(
    base_image, build_base, assert_apm_telemetry
):
    """
    When the go processor timeout
        Then the log should contain "inject process timeout"
    """
    _, stderr = build_base.run(
        [
            "/bin/sh",
            "-c",
            """
            DD_INSTRUMENT_SERVICE_WITH_APM=false printf "#!/bin/sh\\nexit 53\\n" > /opt/datadog/apm/inject/process
            DD_INSTRUMENT_SERVICE_WITH_APM=false chmod +x /opt/datadog/apm/inject/process
            DD_APM_INSTRUMENTATION_DEBUG=true ls
            """,
        ],
        env={
            # Required for Alpine containers
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
        },
    )

    assert "inject process exited with error 53" in stderr
    assert "inject process timeout" in stderr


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
        "alpine:3.20",
    ],
)
def test_preload_telemetry_processor_not_executable(
    base_image, build_base, assert_apm_telemetry
):
    """
    When the go processor cannot be executed
        Then a metric "inject.error" with tag "reason:spawn_processor" must be sent
    """
    _, stderr = build_base.run(
        [
            "/bin/sh",
            "-c",
            """
            DD_INSTRUMENT_SERVICE_WITH_APM=false rm -f /opt/datadog/apm/inject/process
            DD_APM_INSTRUMENTATION_DEBUG=true ls
            """,
        ],
        env={
            # Required for Alpine containers
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
        },
    )

    assert "executing the inject process failed" in stderr
    assert "inject process exited with error 127" in stderr
    assert "using agent URL: unix:///var/run/datadog/apm.socket" in stderr
    assert "using UDS path '/var/run/datadog/apm.socket" in stderr
    assert "sending request to 'http://UDS/telemetry/proxy/api/v2/apmtelemetry'" in stderr

    assert_apm_telemetry(
        [
            {
                "name": "inject.error",
                "tags": [
                    "reason:process_exit_127",
                ],
            },
        ]
    )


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
        "alpine:3.20",
    ],
)
def test_preload_telemetry_processor_invalid_envs(
    base_image, build_base, assert_apm_telemetry
):
    """
    When the go processor returns envs that cannot be parsed
        Then a metric "inject.error" with tag "reason:parse_envs" must be sent
    """
    _, stderr = build_base.run(
        [
            "/bin/sh",
            "-c",
            """
            DD_INSTRUMENT_SERVICE_WITH_APM=false printf "#!/bin/sh\\nprintf '_invalid_'\\n" > /opt/datadog/apm/inject/process
            DD_INSTRUMENT_SERVICE_WITH_APM=false chmod +x /opt/datadog/apm/inject/process
            DD_APM_INSTRUMENTATION_DEBUG=true ls
            """,
        ],
        env={
            # Required for Alpine containers
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
        },
    )

    assert "error while setting envs" in stderr
    assert "using agent URL: unix:///var/run/datadog/apm.socket" in stderr
    assert "using UDS path '/var/run/datadog/apm.socket" in stderr
    assert "sending request to 'http://UDS/telemetry/proxy/api/v2/apmtelemetry'" in stderr

    assert_apm_telemetry(
        [
            {
                "name": "inject.error",
                "tags": [
                    "reason:parse_envs_read_key",
                ],
            },
        ]
    )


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
        "alpine:3.20",
    ],
)
def test_preload_telemetry_tcp_agent_host_and_port(
    base_image, build_base, test_agent, assert_apm_telemetry
):
    """
    Test the telemetry through TCP when the Unix Domain Socket is not available
    """
    stdout, stderr = build_base.run(
        [
            "/bin/sh",
            "-c",
            """
            DD_INSTRUMENT_SERVICE_WITH_APM=false rm -f /opt/datadog/apm/inject/process
            DD_INSTRUMENT_SERVICE_WITH_APM=false mv /var/run /var/run_foo
            DD_APM_INSTRUMENTATION_DEBUG=true ls
            """,
        ],
        env={
            # Required for Alpine containers
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
            "DD_AGENT_HOST": test_agent.ip,
            "DD_TRACE_AGENT_PORT": test_agent.port,
            "DD_INJECT_SENDER_TYPE": "k8s",
        },
    )

    assert f"using agent URL: http://{test_agent.ip}:{test_agent.port}" in stderr
    assert f"sending request to 'http://{test_agent.ip}:{test_agent.port}/telemetry/proxy/api/v2/apmtelemetry'" in stderr

    assert_apm_telemetry(
        [
            {
                "name": "inject.error",
                "tags": [
                    "reason:process_exit_127",
                    "injector_version:unknown",
                    "platform:k8s"
                ],
            },
        ]
    )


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
        "alpine:3.20",
    ],
)
def test_preload_telemetry_tcp_agent_url(
    base_image, build_base, test_agent, assert_apm_telemetry
):
    """
    Test the telemetry through TCP when the Unix Domain Socket is not available
    """
    stdout, stderr = build_base.run(
        [
            "/bin/sh",
            "-c",
            """
            DD_INSTRUMENT_SERVICE_WITH_APM=false rm -f /opt/datadog/apm/inject/process
            DD_INSTRUMENT_SERVICE_WITH_APM=false mv /var/run /var/run_foo
            DD_APM_INSTRUMENTATION_DEBUG=true ls
            """,
        ],
        env={
            # Required for Alpine containers
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
            "DD_TRACE_AGENT_URL": f"http://{test_agent.ip}:{test_agent.port}",
        },
    )

    assert f"using agent URL: http://{test_agent.ip}:{test_agent.port}" in stderr
    assert f"sending request to 'http://{test_agent.ip}:{test_agent.port}/telemetry/proxy/api/v2/apmtelemetry'" in stderr

    assert_apm_telemetry(
        [
            {
                "name": "inject.error",
                "tags": [
                    "reason:process_exit_127",
                    "injector_version:unknown",
                    "platform:host"
                ],
            },
        ]
    )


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
        "alpine:3.20",
    ],
)
def test_preload_telemetry_uds_agent_url(
    base_image, build_base, test_agent, assert_apm_telemetry
):
    """
    Test the telemetry through TCP when the Unix Domain Socket is not available
    """
    _, stderr = build_base.run(
        [
            "/bin/sh",
            "-c",
            """
            DD_INSTRUMENT_SERVICE_WITH_APM=false rm -f /opt/datadog/apm/inject/process
            DD_APM_INSTRUMENTATION_DEBUG=true ls
            """,
        ],
        env={
            # Required for Alpine containers
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
            "DD_TRACE_AGENT_URL": "unix:///var/run/datadog/apm.socket",
        },
    )

    assert "using agent URL: unix:///var/run/datadog/apm.socket" in stderr
    assert "using UDS path '/var/run/datadog/apm.socket" in stderr
    assert "sending request to 'http://UDS/telemetry/proxy/api/v2/apmtelemetry'" in stderr

    assert_apm_telemetry(
        [
            {
                "name": "inject.error",
                "tags": [
                    "reason:process_exit_127",
                    "injector_version:unknown",
                    "platform:host"
                ],
            },
        ]
    )


@pytest.mark.parametrize(
    "base_image",
    [
        "ubuntu:20.04",
        "alpine:3.20",
    ],
)
def test_preload_telemetry_disabled(
    base_image, build_base,
):
    """
    Test the telemetry when it is disabled by the environment variable
    """
    _, stderr = build_base.run(
        [
            "/bin/sh",
            "-c",
            """
            DD_INSTRUMENT_SERVICE_WITH_APM=false rm -f /opt/datadog/apm/inject/process
            DD_APM_INSTRUMENTATION_DEBUG=true ls
            """,
        ],
        env={
            # Required for Alpine containers
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
            "DD_INSTRUMENTATION_TELEMETRY_ENABLED": "false",
        },
    )

    assert "telemetry is disabled by environment variable DD_INSTRUMENTATION_TELEMETRY_ENABLED" in stderr
