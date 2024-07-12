import json
import os
import re

import pytest

from .common import DATADOG_INSTALLER_UBUNTU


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


def _get_logged_telemetry_event(logs: bytes):
    logs = logs.decode()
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
    assert "flag set, not injecting\n" in logs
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
    assert """not injecting; on deny list""" in _scrub_logs(logs)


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
    assert logs == "launcher.preload.so\nlibdd_hook_rust.so\nlibdd_hook_rust_musl.so\n"


def test_no_rust_library(base_image, build_base, injector_version):
    """
    When the process binary does not exist
        Then the hook should not break the application
    """
    logs = build_base.run(
        [
            "/bin/bash",
            "-c",
            "rm /opt/datadog/apm/inject/libdd_hook_rust.so && rm /opt/datadog/apm/inject/libdd_hook_rust_musl.so && ls /opt/datadog/apm/inject/",
        ],
    )
    logs = logs.decode()
    if injector_version == "c":
        # C version print out "error reading file /tmp/dd_process_info_6b297beb-fea4-3a0e-4146-acf71796cdd6"
        logs = "\n".join([l for l in logs.split("\n") if not l.startswith("error")])
    assert logs == "launcher.preload.so\nprocess\n"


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
    assert (
        logs
        == "launcher.preload.so\nlibdd_hook_rust.so\nlibdd_hook_rust_musl.so\nprocess\n"
    )


@pytest.mark.parametrize(
    "base_image_dockerfile", ["RUN apt-get update && apt-get install -y binutils\n"]
)
def test_restrict_unknown_symbols(base_image, build_base):
    """
    Enforcing that unknown symbols are from libdl https://github.com/DataDog/auto_inject/pull/256
    """
    logs = build_base.run(
        [
            "/bin/bash",
            "-c",
            "nm -D /opt/datadog/apm/inject/launcher.preload.so  | grep ' U ' | awk '{print $2}' | sed 's/@.*//' | sort",
        ],
    )
    logs = logs.decode()
    assert logs == "dlclose\ndlerror\ndlopen\ndlsym\n"


@pytest.mark.parametrize(
    "base_image_dockerfile", ["RUN apt-get update && apt-get install -y python3\n"]
)
def test_non_utf8_env(build_base, base_image_dockerfile):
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
    logs = _scrub_logs(logs.decode().strip()).split("\n")[-3:]
    assert logs == [
        """{"level":"debug","ts": TIMESTAMP,"caller":"process/main.go:NNN","msg":"exiting process"}""",
        "done waiting!",
        "True",
    ]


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


@pytest.mark.parametrize(
    "library_dockerfile,is_musl", [(alpine_image_gcc("3.14"), True)]
)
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
            "LD_PRELOAD": "/opt/datadog/apm/inject/launcher.preload.so",
        },
    )
    logs = logs.decode()
    assert "flag set, not injecting\n" in logs


def ubuntu_no_library_installed():
    return f"""
FROM ubuntu:22.04
RUN apt-get update && apt-get install -y python3 default-jre
"""


@pytest.mark.parametrize("library_dockerfile", [ubuntu_no_library_installed()])
@pytest.mark.parametrize(
    "test",
    [
        ("python3 -c 'print(\"hello\")'", "python"),
        ("java -verbose:class || true", "jvm"),
    ],
)
def test_no_installation(build_library_image, library_dockerfile, test):
    """
    Ensure that when the library is not installed the application does not break and telemetry is sent
    """
    command, lang_tag = test
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            command,
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    assert b"no language support found" in logs

    event = _get_logged_telemetry_event(logs)
    assert event["application"]["language_name"] == lang_tag
    assert event["payload"]["series"][0]["metric"] == "inject.error"


def ubuntu_config_image():
    """
    Create an image with a bunch of phony executables that look like user applications but really just
    run env and return.
    """
    return f"""
FROM dd-inject-print-env AS print-env
FROM ubuntu:22.04
RUN apt-get update && apt-get install -y curl
{DATADOG_INSTALLER_UBUNTU}
RUN apt search datadog-apm
RUN apt-get install -y datadog-apm-library-python=2.9.2-1
RUN apt-get install -y datadog-apm-library-java=1.35.0-1
RUN apt-get install -y datadog-apm-library-dotnet
RUN apt-get install -y datadog-apm-library-js
RUN apt-get install -y datadog-apm-library-ruby


COPY --from=print-env /src/print_env /usr/bin/java
COPY --from=print-env /src/print_env /usr/bin/mvn
COPY --from=print-env /src/print_env /usr/bin/python
COPY --from=print-env /src/print_env /usr/bin/dotnet
COPY --from=print-env /src/print_env /usr/bin/node
COPY --from=print-env /src/print_env /usr/bin/ruby
COPY --from=print-env /src/print_env /usr/bin/php

# Temporary fix because PHP has no Debian package
RUN mkdir -p /opt/datadog-packages/datadog-apm-library-php/stable \
    && touch /opt/datadog-packages/datadog-apm-library-php/stable/version
"""


LIBRARY_DEFAULT_ENVS = [
    "DD_LOGS_INJECTION=true",
    "DD_TAGS=_dd.inject:true",
]


@pytest.mark.parametrize("library_dockerfile", [ubuntu_config_image()], ids=["ubuntu"])
@pytest.mark.parametrize(
    "test",
    [
        {
            "name": "java_default_config",
            "cmd": "java -jar myjar.jar",
            "expected_env": LIBRARY_DEFAULT_ENVS
            + [
                "DD_TRACE_ENABLED=true",
                "DD_TRACE_HEALTH_METRICS_ENABLED=true",
                "DD_INJECTION_ENABLED=tracer,service_name",
                "DD_SERVICE=myjar",
                (
                    "JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar "
                    "-XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh "
                    "-XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log"
                ),
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": [
                        "language_name:jvm",
                        "injector_version:unknown",
                        "container_env:host",
                    ],
                },
            ],
        },
        {
            "name": "java_user_install_tracer",
            "cmd": "java -jar myjar.jar -javaagent:/path/to/dd-java-agent.jar",
            "expected_env": [],
        },
        {
            "name": "java_tomcat",
            "cmd": "/usr/bin/java -Djava.util.logging.config.file=/apache-tomcat-9.0.63/conf/logging.properties -Djava.util.logging.manager=org.apache.juli.ClassLoaderLogManager -Djdk.tls.ephemeralDHKeySize=2048 -Djava.protocol.handler.pkgs=org.apache.catalina.webresources -Dorg.apache.catalina.security.SecurityListener.UMASK=0027 -Dignore.endorsed.dirs= -classpath /apache-tomcat-9.0.63/bin/bootstrap.jar:/apache-tomcat-9.0.63/bin/tomcat-juli.jar -Dcatalina.base=/apache-tomcat-9.0.63 -Dcatalina.home=/apache-tomcat-9.0.63 -Djava.io.tmpdir=/apache-tomcat-9.0.63/temp org.apache.catalina.startup.Bootstrap start",
            "expected_env": LIBRARY_DEFAULT_ENVS
            + [
                "DD_TRACE_ENABLED=true",
                "DD_TRACE_HEALTH_METRICS_ENABLED=true",
                "DD_INJECTION_ENABLED=tracer",
                (
                    "JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar "
                    "-XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh "
                    "-XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log"
                ),
            ],
        },
        {
            "name": "java_user_env_var_config",
            "cmd": "java -jar myjar.jar",
            "input_env": [
                "DD_SERVICE=myapp",
            ],
            "expected_env": LIBRARY_DEFAULT_ENVS
            + [
                "DD_TRACE_ENABLED=true",
                "DD_TRACE_HEALTH_METRICS_ENABLED=true",
                "DD_INJECTION_ENABLED=tracer",
                "DD_SERVICE=myapp",
                (
                    "JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar "
                    "-XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh "
                    "-XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log"
                ),
            ],
        },
        {
            "name": "java_with_java_tool",
            "cmd": "java -jar myjar.jar",
            "input_env": [
                "JAVA_TOOL_OPTIONS=-other_option:other",
                "DD_SERVICE=myapp",
            ],
            "expected_env": LIBRARY_DEFAULT_ENVS
            + [
                "DD_TRACE_ENABLED=true",
                "DD_TRACE_HEALTH_METRICS_ENABLED=true",
                "DD_INJECTION_ENABLED=tracer",
                "DD_SERVICE=myapp",
                (
                    "JAVA_TOOL_OPTIONS=-other_option:other -javaagent:/opt/datadog/apm/library/java/dd-java-agent.jar "
                    "-XX:OnError=/tmp/datadog/java/dd_crash_uploader.sh "
                    "-XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log"
                ),
            ],
        },
        {
            "name": "python_default_config",
            "cmd": "python app.py",
            "input_env": ["DD_ENV=dev", "DD_VERSION=1.0"],
            "expected_env": LIBRARY_DEFAULT_ENVS
            + [
                "DD_ENV=dev",
                "DD_VERSION=1.0",
                "DD_TRACE_ENABLED=true",
                "DD_INJECTION_ENABLED=tracer",
                "DD_RUNTIME_METRICS_ENABLED=true",
                "PYTHONPATH=/opt/datadog/apm/library/python",
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": ["language_name:python", "injector_version:unknown"],
                    "application": {
                        "service_name": "unknown",
                        "env": "dev",
                        "service_version": "1.0",
                        "tracer_version": "2.9.2",
                        "language_name": "python",
                        "language_version": "unknown",
                    },
                    "host": {
                        "hostname": AnyStr(),
                        "os": "Ubuntu",
                        "architecture": OneOf("amd64", "arm64"),
                        "os_version": RegexMatches(r"22.04.* LTS \(Jammy Jellyfish\)"),
                    },
                },
            ],
        },
        {
            "name": "python_existing_pythonpath",
            "cmd": "python app.py",
            "input_env": ["PYTHONPATH=/usr/lib/python3.8"],
            "expected_env": LIBRARY_DEFAULT_ENVS
            + [
                "DD_TRACE_ENABLED=true",
                "DD_INJECTION_ENABLED=tracer",
                "DD_RUNTIME_METRICS_ENABLED=true",
                "PYTHONPATH=/usr/lib/python3.8:/opt/datadog/apm/library/python",
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": [
                        "language_name:python",
                        "injector_version:unknown",
                        "container_env:host",
                    ],
                },
            ],
        },
        {
            "name": "python_existing_pythonpath_trace_config",
            "cmd": "python app.py",
            "input_env": [
                "PYTHONPATH=/usr/lib/python3.8",
                "DD_TRACE_ENABLED=false",
                "DD_TAGS=host:a",
            ],
            "expected_env": [
                "DD_LOGS_INJECTION=true",
                "DD_TRACE_ENABLED=false",
                "DD_INJECTION_ENABLED=tracer",
                "DD_RUNTIME_METRICS_ENABLED=true",
                "PYTHONPATH=/usr/lib/python3.8:/opt/datadog/apm/library/python",
                "DD_TAGS=host:a,_dd.inject:true",
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": [
                        "language_name:python",
                        "injector_version:unknown",
                        "container_env:host",
                    ],
                },
            ],
        },
        {
            "name": "python_docker_metrics",
            "cmd": "python app.py",
            "input_env": ["DD_INJECT_SENDER_TYPE=docker"],
            "expected_env": [
                "DD_INJECT_SENDER_TYPE=docker",
                "DD_LOGS_INJECTION=true",
                "DD_TRACE_ENABLED=true",
                "DD_INJECTION_ENABLED=tracer",
                "DD_RUNTIME_METRICS_ENABLED=true",
                "PYTHONPATH=/opt/datadog/apm/library/python",
                "DD_TAGS=_dd.inject:true",
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": [
                        "language_name:python",
                        "injector_version:unknown",
                        "container_env:docker",
                    ],
                },
            ],
        },
        {
            "name": "dotnet_default_config",
            "cmd": "dotnet app",
            "expected_env": LIBRARY_DEFAULT_ENVS
            + [
                "DD_TRACE_ENABLED=true",
                "CORECLR_ENABLE_PROFILING=1",
                "CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
                "CORECLR_PROFILER_PATH=/opt/datadog/apm/library/dotnet/Datadog.Trace.ClrProfiler.Native.so",
                "DD_DOTNET_TRACER_HOME=/opt/datadog/apm/library/dotnet",
                "DD_INJECTION_ENABLED=tracer",
                "DD_RUNTIME_METRICS_ENABLED=true",
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": ["language_name:dotnet", "injector_version:unknown"],
                },
            ],
        },
        {
            "name": "dotnet_not_instrumented",
            "cmd": "dotnet",
            "expected_env": [],
        },
        {
            "name": "nodejs_default_config",
            "cmd": "node app.js",
            "expected_env": LIBRARY_DEFAULT_ENVS
            + [
                "DD_TRACING_ENABLED=true",
                "NODE_OPTIONS=--require /opt/datadog/apm/library/nodejs/node_modules/dd-trace/init",
                "DD_INJECTION_ENABLED=tracer",
                "DD_RUNTIME_METRICS_ENABLED=true",
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": [
                        "language_name:nodejs",
                        "injector_version:unknown",
                        "container_env:host",
                    ],
                },
            ],
        },
        {
            "name": "nodejs_with_node_options",
            "cmd": "node app.js",
            "input_env": [
                "NODE_OPTIONS=--require another/thing",
            ],
            "expected_env": LIBRARY_DEFAULT_ENVS
            + [
                "DD_TRACING_ENABLED=true",
                "NODE_OPTIONS=--require another/thing --require /opt/datadog/apm/library/nodejs/node_modules/dd-trace/init",
                "DD_INJECTION_ENABLED=tracer",
                "DD_RUNTIME_METRICS_ENABLED=true",
            ],
        },
        {
            "name": "ruby_default_config",
            "cmd": "ruby app.rb",
            "expected_env": LIBRARY_DEFAULT_ENVS
            + [
                "DD_TRACE_ENABLED=true",
                "RUBYOPT=-r/opt/datadog/apm/library/ruby/host_inject",
                "DD_INJECTION_ENABLED=tracer,service_name",
                "DD_RUNTIME_METRICS_ENABLED=true",
                "DD_SERVICE=app.rb",
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": [
                        "language_name:ruby",
                        "injector_version:unknown",
                        "container_env:host",
                    ],
                },
            ],
        },
        {
            "name": "php_default_config",
            "cmd": "php app.php",
            "expected_env": LIBRARY_DEFAULT_ENVS
            + [
                "DD_TRACE_ENABLED=true",
                "PHP_INI_SCAN_DIR=:/opt/datadog-packages/datadog-apm-library-php/stable/linux-gnu/loader",
                "DD_LOADER_PACKAGE_PATH=/opt/datadog-packages/datadog-apm-library-php/stable",
                "DD_INJECTION_ENABLED=tracer",
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": [
                        "language_name:php",
                        "injector_version:unknown",
                        "container_env:host",
                    ],
                },
            ],
        },
        {
            "name": "java_ignore_arguments",
            "cmd": "java -jar myjar.jar --ignore-me",
            "input_env": ["DD_JAVA_IGNORED_ARGS=--ignore-me"],
            "expected_env": ["DD_JAVA_IGNORED_ARGS=--ignore-me"],
            "expected_apm_metrics": [
                {
                    "name": "inject.ignore",
                    "tags": [
                        "language_name:jvm",
                        "injector_version:unknown",
                        "container_env:host",
                    ],
                },
            ],
        },
        {
            "name": "mvn_not_instrumented",
            "cmd": "mvn",
            "expected_env": [],
        },
        {
            "name": "java_JAVA_TOOL_OPTIONS_too_long",
            "cmd": "java -jar myjar.jar",
            "input_env": [
                "JAVA_TOOL_OPTIONS=" + "A" * 1024,
            ],
            "expected_env": [
                # Output not modified
                "JAVA_TOOL_OPTIONS="
                + "A" * 1024,
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.error",
                    "tags": ["language_name:jvm", "injector_version:unknown"],
                    "application": {
                        "service_name": "myjar",
                        "env": "",
                        "tracer_version": "1.35.0",
                        "language_name": "jvm",
                        "language_version": "unknown",
                    },
                },
            ],
        },
        {
            "name": "java_builtin_ignore",
            "cmd": "java -version",
            "expected_env": [],
            "expected_apm_metrics": [
                {
                    "name": "inject.ignore",
                    "tags": [
                        "language_name:jvm",
                        "injector_version:unknown",
                        "reason:builtin",
                    ],
                    "application": {
                        "service_name": "unknown",
                        "env": "",
                        "tracer_version": "1.35.0",
                        "language_name": "jvm",
                        "language_version": "unknown",
                    },
                },
            ],
        },
        {
            "name": "java_user_ignore",
            "cmd": "java -other",
            "input_env": ["DD_JAVA_IGNORED_ARGS=-other"],
            "expected_env": ["DD_JAVA_IGNORED_ARGS=-other"],
            "expected_apm_metrics": [
                {
                    "name": "inject.ignore",
                    "tags": [
                        "language_name:jvm",
                        "injector_version:unknown",
                        "reason:user_args",
                    ],
                    "application": {
                        "service_name": "unknown",
                        "env": "",
                        "tracer_version": "1.35.0",
                        "language_name": "jvm",
                        "language_version": "unknown",
                    },
                },
            ],
        },
    ],
    ids=lambda test: test["name"],
)
def test_injection(
    build_print_env, build_library_image, library_dockerfile, test, test_agent
):
    env = test.get("input_env", [])
    env += ["DD_APM_RECEIVER_SOCKET=/var/run/datadog/apm.socket"]
    logs = build_library_image.run(test["cmd"].split(" "), env=env).decode().strip()

    # Opt for explicit ignoring of certain envs so that we can do an exact match on the envs
    # This avoids accidentally injecting an env that we didn't expect.
    def _ignore(e):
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

    # Sort the envs to make the diff more stable and easier to read
    actual_envs = sorted([e for e in logs.split("\n") if not _ignore(e)])
    expected_envs = sorted([e for e in test.get("expected_env", [])])
    assert actual_envs == expected_envs

    if "expected_apm_metrics" in test:
        expected_apm_metrics = test["expected_apm_metrics"]
        test_agent.wait_for_telemetry_event("generate-metrics")
        events = [
            e for e in test_agent.telemetry() if e["request_type"] == "generate-metrics"
        ]
        for m in expected_apm_metrics:
            e = next(
                (e for e in events if e["payload"]["series"][0]["metric"] == m["name"]),
                None,
            )
            assert (
                e is not None
            ), f"Expected metric {m['name']} not found in telemetry, got {events}"

            # Check the service info
            if "application" in m:
                assert e["application"] == m["application"]

            # Check the host info
            if "host" in m:
                assert e["host"] == m["host"]

            # Assert that metric is a count of 1
            assert len(e["payload"]["series"]) == 1
            assert e["payload"]["series"][0]["points"][0][1] == 1
            assert e["payload"]["series"][0]["type"] == "count"

            # Check the tags
            for t in m["tags"]:
                if t.startswith("language_name:"):
                    assert e["application"]["language_name"] == t.split(":")[1]
                    continue

                assert any(
                    t in s for s in e["payload"]["series"][0]["tags"]
                ), f"Expected tag '{t}' not found in telemetry, got tags {e['payload']['series'][0]['tags']}"
