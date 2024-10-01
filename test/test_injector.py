import json
import platform
import re

import pytest
import msgpack

from test.test_dotnet import dotnet_oci_profiling_enabled_image

from .common import (
    DATADOG_INSTALLER_UBUNTU,
    oci_package_language,
    parse_docker_base_image,
)
from .test_python import ubuntu_python_image


def arch():
    return "arm64" if platform.machine() == "aarch64" else "amd64"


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
def test_disabled(base_image, build_base, shell):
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


@pytest.mark.parametrize("shell", ["/bin/ash"])
@pytest.mark.parametrize(
    "base_image",
    [
        "busybox:1.36",
        "busybox:1.34",
    ],
)
def test_busybox_dynamic(base_image, build_base, shell):
    logs = build_base.run(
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
    logs = logs.decode()
    assert "flag set, not injecting\n" in logs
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
def test_busybox_static(base_image, build_base, shell):
    logs = build_base.run(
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
    logs = logs.decode()
    assert "process" in logs


@pytest.mark.parametrize(
    "base_image,command",
    [
        ("ubuntu:22.04", "ls home"),
        ("ubuntu:20.04", "ls home"),
        ("debian:10", "ls home"),
        ("debian:12", "ls home"),
        ("centos:8", "yum --version"),
        ("fedora:37", "yum --version"),
        ("fedora:40", "yum --version"),
    ],
)
def test_deny_list(base_image, command, build_base):
    """
    When a program is run that is on the deny list (like `ls`)
        Then the program should be ignored
    """
    logs = build_base.run(
        [
            "/bin/bash",
            "-c",
            command,
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    logs = logs.decode()
    assert """not injecting; on deny list""" in _scrub_logs(logs)


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_python_image("22.04")], ids=parse_docker_base_image
)
def test_shell_script_deny(build_library_image, library_dockerfile):
    logs = build_library_image.run(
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
    logs: str = logs.decode()
    assert '"reason":"shell script argument filename match"' in logs
    assert logs.endswith("""[datadog_preload_hook] debug flag set, running injection
[datadog_preload_hook] disabled flag set, not injecting
Traceback (most recent call last):
  File "<string>", line 1, in <module>
ModuleNotFoundError: No module named 'ddtrace'
""")


def test_no_process_binary(base_image, build_base):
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
    assert logs == "launcher.preload.so\n"


def test_bad_process_binary(base_image, build_base):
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
    assert logs == "launcher.preload.so\nprocess\n"


@pytest.mark.parametrize(
    "base_image_dockerfile",
    ["RUN apt-get update && apt-get install -y binutils\n"],
    ids=["base"],
)
def test_restrict_unknown_symbols(base_image, build_base):
    """
    Enforce that we don't depend on unwanted symbols
    """
    logs = build_base.run(
        [
            "/bin/bash",
            "-c",
            "nm -D /opt/datadog/apm/inject/launcher.preload.so  | grep ' U ' | awk '{print $2}' | sed 's/@.*//' | sort",
        ],
    )
    logs = logs.decode()
    assert (
        logs
        == """__environ
__errno_location
close
confstr
dup2
environ
execv
exit
fcntl
fork
fprintf
fputc
fputs
fwrite
getenv
getpid
memset
open
pipe
read
readlink
setenv
sprintf
stderr
strcmp
strerror
strtoll
syscall
sysconf
unsetenv
waitpid
"""
    )


@pytest.mark.parametrize(
    "base_image_dockerfile",
    ["RUN apt-get update && apt-get install -y binutils\n"],
    ids=["base"],
)
def test_restrict_exported_symbols(base_image, build_base):
    """
    Enforce that we don't export unwanted symbols
    """
    logs = build_base.run(
        [
            "/bin/bash",
            "-c",
            "nm -D /opt/datadog/apm/inject/launcher.preload.so  | grep -E ' (A|B|D|G|R|S|T|V|W) ' | awk '{print $3}' | sed 's/@.*//' | sort",
        ],
    )
    logs: str = logs.decode()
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
    "library_dockerfile", [alpine_image_gcc("3.14")], ids=parse_docker_base_image
)
def test_musl_disabled(build_library_image, library_dockerfile):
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
    assert event["application"]["language_name"] == lang_tag, event["application"]
    assert event["payload"]["series"][0]["metric"] == "inject.skip"
    assert event["payload"]["series"][0]["tags"] == [
        "reason:library_not_installed",
        "injector_version:unknown",
        "platform:host",
    ]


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

{oci_package_language("apm-library-python-package", "2.12.2")}
{oci_package_language("apm-library-java-package", "1.35.0")}
{oci_package_language("apm-library-dotnet-package", "3.2.0")}
{oci_package_language("apm-library-js-package", "5.22.0")}
{oci_package_language("apm-library-ruby-package", "2.3.0")}

COPY --from=print-env /src/print_env /usr/bin/java
COPY --from=print-env /src/print_env /usr/bin/mvn
COPY --from=print-env /src/print_env /usr/bin/python
COPY --from=print-env /src/print_env /usr/bin/dotnet
COPY --from=print-env /src/print_env /usr/bin/node
COPY --from=print-env /src/print_env /usr/bin/ruby
COPY --from=print-env /src/print_env /usr/bin/php
COPY --from=print-env /src/print_env /usr/bin/ls

RUN mkdir -p /etc/datadog-agent/inject
# Temporary fix because PHP has no Debian package
RUN mkdir -p /opt/datadog-packages/datadog-apm-library-php/stable \
    && touch /opt/datadog-packages/datadog-apm-library-php/stable/version
"""


LIBRARY_DEFAULT_ENVS = [
    "DD_LOGS_INJECTION=true",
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
            "name": "java_default_config",
            "cmd": "java -jar myjar.jar",
            "expected_env": LIBRARY_DEFAULT_ENVS
            + [
                "DD_TRACE_ENABLED=true",
                "DD_TRACE_HEALTH_METRICS_ENABLED=true",
                "DD_INJECTION_ENABLED=tracer,service_name",
                "DD_SERVICE=myjar",
                (
                    "JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog-packages/datadog-apm-library-java/1.35.0/dd-java-agent.jar "
                    "-XX:+IgnoreUnrecognizedVMOptions "
                    '-XX:OnError="/tmp/datadog/java/dd_crash_uploader.sh %p" '
                    "-XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log "
                    '-XX:OnOutOfMemoryError="/tmp/datadog/java/dd_oome_notifier.sh %p"'
                ),
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": [
                        "language_name:jvm",
                        "injector_version:unknown",
                        "platform:host",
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
                    "JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog-packages/datadog-apm-library-java/1.35.0/dd-java-agent.jar "
                    "-XX:+IgnoreUnrecognizedVMOptions "
                    '-XX:OnError="/tmp/datadog/java/dd_crash_uploader.sh %p" '
                    "-XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log "
                    '-XX:OnOutOfMemoryError="/tmp/datadog/java/dd_oome_notifier.sh %p"'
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
                    "JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog-packages/datadog-apm-library-java/1.35.0/dd-java-agent.jar "
                    "-XX:+IgnoreUnrecognizedVMOptions "
                    '-XX:OnError="/tmp/datadog/java/dd_crash_uploader.sh %p" '
                    "-XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log "
                    '-XX:OnOutOfMemoryError="/tmp/datadog/java/dd_oome_notifier.sh %p"'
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
                    "JAVA_TOOL_OPTIONS=-other_option:other -javaagent:/opt/datadog-packages/datadog-apm-library-java/1.35.0/dd-java-agent.jar "
                    "-XX:+IgnoreUnrecognizedVMOptions "
                    '-XX:OnError="/tmp/datadog/java/dd_crash_uploader.sh %p" '
                    "-XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log "
                    '-XX:OnOutOfMemoryError="/tmp/datadog/java/dd_oome_notifier.sh %p"'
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
                "PYTHONPATH=/opt/datadog-packages/datadog-apm-library-python/2.12.2",
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": [
                        "language_name:python",
                        "injector_version:unknown",
                        "platform:host",
                    ],
                    "application": {
                        "service_name": "unknown",
                        "env": "dev",
                        "service_version": "1.0",
                        "tracer_version": "2.12.2",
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
                "PYTHONPATH=/usr/lib/python3.8:/opt/datadog-packages/datadog-apm-library-python/2.12.2",
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": [
                        "language_name:python",
                        "injector_version:unknown",
                        "platform:host",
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
                "DD_TELEMETRY_FORWARDER_PATH=/opt/datadog/apm/inject/process",
            ],
            "expected_env": [
                "DD_LOGS_INJECTION=true",
                "DD_TRACE_ENABLED=false",
                "DD_INJECTION_ENABLED=tracer",
                "DD_RUNTIME_METRICS_ENABLED=true",
                "PYTHONPATH=/usr/lib/python3.8:/opt/datadog-packages/datadog-apm-library-python/2.12.2",
                "DD_TAGS=host:a,_dd.injection.mode:host",
                "DD_TELEMETRY_FORWARDER_PATH=/opt/datadog/apm/inject/process",
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": [
                        "language_name:python",
                        "injector_version:unknown",
                        "platform:host",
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
                "PYTHONPATH=/opt/datadog-packages/datadog-apm-library-python/2.12.2",
                "DD_TAGS=_dd.injection.mode:docker",
                "DD_TELEMETRY_FORWARDER_PATH=/opt/datadog/apm/inject/process",
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": [
                        "language_name:python",
                        "injector_version:unknown",
                        "platform:docker",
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
                "CORECLR_PROFILER_PATH=/opt/datadog-packages/datadog-apm-library-dotnet/3.2.0/Datadog.Trace.ClrProfiler.Native.so",
                "DD_DOTNET_TRACER_HOME=/opt/datadog-packages/datadog-apm-library-dotnet/3.2.0",
                "LD_PRELOAD=/opt/datadog-packages/datadog-apm-library-dotnet/3.2.0/continuousprofiler/Datadog.Linux.ApiWrapper.x64.so",
                "DD_INJECTION_ENABLED=tracer",
                "DD_RUNTIME_METRICS_ENABLED=true",
            ]
            + [  # crash tracking variables
                "COMPlus_DbgEnableMiniDump=1",
                "COMPlus_DbgMiniDumpName=datadog_crashtracking",
                "DOTNET_DbgEnableMiniDump=1",
                "DOTNET_DbgMiniDumpName=datadog_crashtracking",
                "DD_INTERNAL_CRASHTRACKING_PASSTHROUGH=0",
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": [
                        "language_name:dotnet",
                        "injector_version:unknown",
                        "platform:host",
                    ],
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
                "NODE_OPTIONS=--require /opt/datadog-packages/datadog-apm-library-js/5.22.0/node_modules/dd-trace/init",
                "DD_INJECTION_ENABLED=tracer",
                "DD_RUNTIME_METRICS_ENABLED=true",
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.success",
                    "tags": [
                        "language_name:nodejs",
                        "injector_version:unknown",
                        "platform:host",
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
                "NODE_OPTIONS=--require another/thing --require /opt/datadog-packages/datadog-apm-library-js/5.22.0/node_modules/dd-trace/init",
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
                "RUBYOPT=-r/opt/datadog-packages/datadog-apm-library-ruby/2.3.0/auto_inject",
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
                        "platform:host",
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
                        "platform:host",
                    ],
                },
            ],
        },
        {
            "name": "php_ignore_arguments",
            "cmd": "php index.php --ignore-me",
            "input_env": ["DD_PHP_IGNORED_ARGS=--ignore-me"],
            "expected_env": ["DD_PHP_IGNORED_ARGS=--ignore-me"],
            "expected_apm_metrics": [],
        },
        {
            "name": "java_ignore_arguments",
            "cmd": "java -jar myjar.jar --ignore-me",
            "input_env": ["DD_JAVA_IGNORED_ARGS=--ignore-me"],
            "expected_env": ["DD_JAVA_IGNORED_ARGS=--ignore-me"],
            "expected_apm_metrics": [],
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
                "JAVA_TOOL_OPTIONS=" + "A" * 1024,
            ],
            "expected_apm_metrics": [
                {
                    "name": "inject.error",
                    "tags": [
                        "language_name:jvm",
                        "injector_version:unknown",
                        "platform:host",
                        "reason:error_language_support_env_var_java_tool_options_is_too_long_to_merge",
                    ],
                    "application": {
                        "service_name": "myjar",
                        "env": "unknown",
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
            "expected_apm_metrics": [],
        },
        {
            "name": "deny_list_builtin",
            "cmd": "ls",
            "expected_env": [],
            # No metrics expected since this is a builtin ignore so we don't emit metrics
            # for perf.
            "expected_apm_metrics": [],
        },
        {
            "name": "tracer_config_file_overrides_all_config",
            "cmd": "java -jar myjar.jar",
            "host_cfg": """---
version: 1
config_sources: LOCAL:/etc/datadog-agent/inject/tracer.yaml
""",
            "tracer_cfg": """---
tracing_enabled: false
""",
            "expected_env": [
                "DD_INJECTION_ENABLED=tracer,service_name",
                "DD_SERVICE=myjar",
                "DD_TAGS=_dd.injection.mode:host",
                "DD_TELEMETRY_FORWARDER_PATH=/opt/datadog/apm/inject/process",
                "DD_TRACE_ENABLED=false",
                'JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog-packages/datadog-apm-library-java/1.35.0/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError="/tmp/datadog/java/dd_crash_uploader.sh %p" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError="/tmp/datadog/java/dd_oome_notifier.sh %p"',
            ],
        },
        {
            "name": "config_file_env_does_not_work",
            "cmd": "java -jar myjar.jar",
            "host_cfg": """---
version: 1
env: prod
""",
            "expected_env": [
                "DD_INJECTION_ENABLED=tracer,service_name",
                "DD_LOGS_INJECTION=true",
                "DD_SERVICE=myjar",
                "DD_TAGS=_dd.injection.mode:host",
                "DD_TELEMETRY_FORWARDER_PATH=/opt/datadog/apm/inject/process",
                "DD_TRACE_ENABLED=true",
                "DD_TRACE_HEALTH_METRICS_ENABLED=true",
                # "DD_ENV=prod",  # Bug?
                'JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog-packages/datadog-apm-library-java/1.35.0/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError="/tmp/datadog/java/dd_crash_uploader.sh %p" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError="/tmp/datadog/java/dd_oome_notifier.sh %p"',
            ],
        },
        {
            "name": "config_file_config_source_dne",
            "cmd": "java -jar myjar.jar",
            "host_cfg": """---
config_sources: LOCAL:/etc/datadog-agent/inject/does_not_exist.yaml
""",
            "expected_env": [
                "DD_INJECTION_ENABLED=tracer,service_name",
                "DD_LOGS_INJECTION=true",
                "DD_SERVICE=myjar",
                "DD_TAGS=_dd.injection.mode:host",
                "DD_TELEMETRY_FORWARDER_PATH=/opt/datadog/apm/inject/process",
                "DD_TRACE_ENABLED=true",
                "DD_TRACE_HEALTH_METRICS_ENABLED=true",
                'JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog-packages/datadog-apm-library-java/1.35.0/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError="/tmp/datadog/java/dd_crash_uploader.sh %p" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError="/tmp/datadog/java/dd_oome_notifier.sh %p"',
            ],
        },
        {
            "name": "config_file_config_source_additional_envs",
            "cmd": "java -jar myjar.jar",
            "host_cfg": """---
config_sources: LOCAL:/etc/datadog-agent/inject/tracer.yaml
""",
            "tracer_cfg": """---
additional_environment_variables:
  - key: SOME_PATH  # this should be ignored
    value: /path/to/something
  - key: DD_OTHER_VAL
    value: other
""",
            "expected_env": [
                "DD_INJECTION_ENABLED=tracer,service_name",
                "DD_SERVICE=myjar",
                "DD_TAGS=_dd.injection.mode:host",
                "DD_TELEMETRY_FORWARDER_PATH=/opt/datadog/apm/inject/process",
                'JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog-packages/datadog-apm-library-java/1.35.0/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError="/tmp/datadog/java/dd_crash_uploader.sh %p" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError="/tmp/datadog/java/dd_oome_notifier.sh %p"',
                "DD_OTHER_VAL=other",
                "SOME_PATH=/path/to/something",  # TODO: this should be ignored
            ],
        },
        {
            "name": "config_file_config_source_all_settings",
            "cmd": "java -jar myjar.jar",
            "host_cfg": """---
config_sources: LOCAL:/etc/datadog-agent/inject/tracer.yaml
""",
            "tracer_cfg": """---
tracing_enabled: true
log_injection_enabled: false
health_metrics_enabled: false
runtime_metrics_enabled: true
tracing_sampling_rate: 0.2
tracing_rate_limit: 80
tracing_tags: ["tag1:value1", "tag2:value2"]
tracing_header_tags:
  - header: x-datadog-trace-id
    tag_name: trace_id
tracing_service_mapping:
  - from_key: service
    to_name: service_name
tracing_debug: false
tracing_log_level: debug
tracing_methods: ["path.to.Class.method", "path.to.Class.method2"]
additional_environment_variables:
  - key: DD_OTHER_VAL
    value: other
""",
            "expected_env": [
                "DD_INJECTION_ENABLED=tracer,service_name",
                "DD_LOGS_INJECTION=false",
                "DD_SERVICE=myjar",
                "DD_SERVICE_MAPPING=service:service_name",
                "DD_TAGS=,tag1:value1,tag2:value2,_dd.injection.mode:host",  # TODO: invalid tag string
                "DD_TELEMETRY_FORWARDER_PATH=/opt/datadog/apm/inject/process",
                # "DD_TRACE_DEBUG=false",  # not supported in java
                "DD_TRACE_ENABLED=true",
                "DD_TRACE_HEADER_TAGS=x-datadog-trace-id:trace_id",
                "DD_TRACE_HEALTH_METRICS_ENABLED=false",
                "DD_TRACE_METHODS=path.to.Class.method;path.to.Class.method2",
                # "DD_TRACE_LOG_LEVEL=debug",  # not supported in java
                "DD_TRACE_SAMPLE_RATE=0.20",
                # "DD_TRACE_RATE_LIMIT=80",  # not supported in java
                'JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog-packages/datadog-apm-library-java/1.35.0/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError="/tmp/datadog/java/dd_crash_uploader.sh %p" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError="/tmp/datadog/java/dd_oome_notifier.sh %p"',
                "DD_OTHER_VAL=other",
            ],
        },
        {
            "name": "no_service_name_generation",
            "cmd": "java -jar myjar.jar",
            "input_env": ["DD_GENERATE_DD_SERVICE=false"],
            "expected_env": [
                "DD_GENERATE_DD_SERVICE=false",
                "DD_INJECTION_ENABLED=tracer",
                "DD_LOGS_INJECTION=true",
                "DD_TAGS=_dd.injection.mode:host",
                "DD_TELEMETRY_FORWARDER_PATH=/opt/datadog/apm/inject/process",
                "DD_TRACE_ENABLED=true",
                "DD_TRACE_HEALTH_METRICS_ENABLED=true",
                # "DD_ENV=prod",  # Bug?
                'JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog-packages/datadog-apm-library-java/1.35.0/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError="/tmp/datadog/java/dd_crash_uploader.sh %p" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError="/tmp/datadog/java/dd_oome_notifier.sh %p"',
            ],
        },
        {
            "name": "bad_config_file",
            "cmd": "java -jar myjar.jar",
            "host_cfg": """
fdaslfd:fdasfdas:fdsafda:
""",
            "expected_env": [
                "DD_INJECTION_ENABLED=tracer,service_name",
                "DD_LOGS_INJECTION=true",
                "DD_SERVICE=myjar",
                "DD_TAGS=_dd.injection.mode:host",
                "DD_TELEMETRY_FORWARDER_PATH=/opt/datadog/apm/inject/process",
                "DD_TRACE_ENABLED=true",
                "DD_TRACE_HEALTH_METRICS_ENABLED=true",
                'JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog-packages/datadog-apm-library-java/1.35.0/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError="/tmp/datadog/java/dd_crash_uploader.sh %p" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError="/tmp/datadog/java/dd_oome_notifier.sh %p"',
            ],
            "expected_apm_metrics": [],
        },
    ],
    ids=lambda test: test["name"],
)
def test_injection(
    build_print_env,
    build_library_image,
    library_dockerfile,
    test,
    test_agent,
    assert_apm_telemetry,
):
    # Configure the test for the test agent
    env = test.get("input_env", [])
    env += ["DD_APM_RECEIVER_SOCKET=/var/run/datadog/apm.socket"]

    # Build the test command. If config files are specified write those out before running the test command.
    test_cmd = test["cmd"]
    host_cfg = test.get("host_cfg", None)
    host_cfg_cmd = (
        f"echo '{host_cfg}' > /etc/datadog-agent/inject/host_config.yaml"
        if host_cfg
        else None
    )
    tracer_cfg = test.get("tracer_cfg", None)
    tracer_cfg_cmd = (
        f"echo '{tracer_cfg}' > /etc/datadog-agent/inject/tracer.yaml"
        if tracer_cfg
        else None
    )
    if host_cfg_cmd is None or tracer_cfg_cmd is None:
        cmd = test_cmd.split(" ")
    else:
        # bash will be instrumented and may have metrics emitted
        cmd = " && ".join(
            c for c in [host_cfg_cmd, tracer_cfg_cmd, test_cmd] if c is not None
        )
        cmd = ["bash", "-c", cmd]

    # Run the command and capture the output
    logs = build_library_image.run(cmd, env=env).decode().strip()

    print(logs)
    # Sort the envs to make the diff more stable and easier to read
    actual_envs = sorted([e for e in logs.split("\n") if not _ignore_envs(e)])
    expected_envs = sorted([e for e in test.get("expected_env", [])])
    assert actual_envs == expected_envs

    if "expected_apm_metrics" in test:
        assert_apm_telemetry(test["expected_apm_metrics"])


@pytest.mark.parametrize("library_dockerfile", [ubuntu_config_image()], ids=["ubuntu"])
@pytest.mark.parametrize(
    "service_name",
    ["abcd", "אבּגּדשׁשׂ", "日本語", "with a space"],
)
def test_utf8_handling(
    build_print_env, build_library_image, library_dockerfile, service_name
):
    """
    Test that non ascii values are correctly handled in service names
    """
    logs = build_library_image.run(
        [
            "/bin/bash",
            "-c",
            f"""
            mkdir '{service_name}'
            touch '{service_name}'/__init__.py

            python '{service_name}'
            """,
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    logs = _scrub_logs(logs.decode().strip()).split("\n")
    dd_service = [env for env in logs if env.startswith("DD_SERVICE=")]
    assert len(dd_service) == 1
    assert dd_service[0] == f"DD_SERVICE={service_name}"


def ubuntu_djm_config():
    host_cfg = """---
version: 1
config_sources: LOCAL:/etc/datadog-agent/inject/tracer.yaml""".replace("\n", "\\n")
    second_cfg = """---
version: 1
config_sources: LOCAL:/etc/datadog-agent/inject/tracer.yaml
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
RUN echo "{host_cfg}" > /etc/datadog-agent/inject/host_config.yaml
RUN echo "{second_cfg}" > /etc/datadog-agent/inject/tracer.yaml

COPY --from=print-env /src/print_env /usr/bin/java
"""


@pytest.mark.parametrize(
    "library_dockerfile",
    [ubuntu_djm_config()],
    ids=parse_docker_base_image,
)
def test_djm_config(library_dockerfile, build_library_image):
    logs = build_library_image.run(["java", "-jar", "myjar.jar"]).decode().strip()

    # Sort the envs to make the diff more stable and easier to read
    actual_envs = sorted([e for e in logs.split("\n") if not _ignore_envs(e)])
    assert actual_envs == [
        "DD_INJECTION_ENABLED=tracer,service_name",
        "DD_INTEGRATIONS_ENABLED=false",
        "DD_INTEGRATION_SPARK_ENABLED=true",
        "DD_SERVICE=myjar",
        "DD_TAGS=_dd.injection.mode:host",
        "DD_TELEMETRY_FORWARDER_PATH=/opt/datadog/apm/inject/process",
        "DD_TRACE_AGENT_URL=http://localhost:8126",
        "DD_TRACE_EXPERIMENTAL_LONG_RUNNING_ENABLED=true",
        'JAVA_TOOL_OPTIONS=-javaagent:/opt/datadog-packages/datadog-apm-library-java/1.35.0/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError="/tmp/datadog/java/dd_crash_uploader.sh %p" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError="/tmp/datadog/java/dd_oome_notifier.sh %p"',
    ]


def output_injection_image():
    return f"""
    FROM dd-inject-print-env AS print-env
    FROM ubuntu:22.04
    RUN apt-get update && apt-get install -y curl
    {DATADOG_INSTALLER_UBUNTU}
    {oci_package_language("apm-library-python-package", "latest")}

    COPY --from=print-env /src/print_env /usr/bin/python
    COPY --from=print-env /src/fake_injector fake_injector
    """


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
[datadog_preload_hook] error while setting envs
[datadog_preload_hook] out of bound buffer slice
""",
        },
        {
            "id": "truncated_response",
            "output": b"\0",
            "logs": """[datadog_preload_hook] done waiting!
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
[datadog_preload_hook] error while setting envs
[datadog_preload_hook] out of bound buffer slice
""",
        },
        {
            "id": "non_zero_terminated_string",
            "output": b"\0\0\0\0\0\0\0\1\0\0\0\0\0\0\0\2ab",
            "logs": """[datadog_preload_hook] done waiting!
[datadog_preload_hook] error while setting envs
[datadog_preload_hook] tried to deserialize invalid string not null-terminated
""",
        },
        {
            "id": "truncated_string",
            "output": b"\0\0\0\0\0\0\0\1\0\0\0\0\0\0\0\25ab",
            "logs": """[datadog_preload_hook] done waiting!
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
[datadog_preload_hook] error while running inject process
[datadog_preload_hook] inject process error
""",
        },
    ],
    ids=lambda t: t["id"],
)
def test_injection_output_parsing(
    build_print_env, library_dockerfile, test, build_library_image, tmp_path
):
    output_file = tmp_path / "output"
    with open(output_file, "wb") as f:
        f.write(test["output"])
    container = build_library_image.run(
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
            "_DD_FAKE_INJECTOR_OUTPUT_FILE": "/tmp/output_file",
        },
        volumes=[f"{output_file}:/tmp/output_file"],
        detach=True,
    )
    try:
        container.wait()
        stdout = container.logs(stdout=True, stderr=False)
        stderr = container.logs(stdout=False, stderr=True)
    finally:
        container.remove(force=True)
    stdout = stdout.decode()
    stderr = stderr.decode()
    assert stderr.endswith(test["logs"])
    if "envs" in test:
        for e in test["envs"]:
            assert e in stdout


def ubuntu_requirements_image(requirements_json):
    """
    Create an image whic with a bunch of phony executables that look like user applications but really just
    run env and return.
    """
    return f"""
FROM dd-inject-print-env AS print-env
FROM ubuntu:22.04
RUN apt-get update && apt-get install -y curl
{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-dotnet-package", "latest")}

COPY --from=print-env /src/print_env /usr/bin/dotnet

RUN mkdir -p /etc/datadog-agent/inject

# Put this in the deb install path
RUN echo '{requirements_json}' > /opt/datadog-packages/datadog-apm-library-dotnet/stable/requirements.json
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
            "name": "dotnet_default_config",
            "cmd": "dotnet app",
            "success": True,
        },
        {
            "name": "dotnet_not_instrumented",
            "cmd": "dotnet",
            "success": False,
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
    logs = build_library_image.run(cmd, env=env).decode().strip()

    if test["success"]:
        assert_apm_telemetry(
            [
                {
                    "name": "inject.success",
                    "tags": [
                        "language_name:dotnet",
                        "injector_version:unknown",
                        "platform:host",
                    ],
                },
            ]
        )
    else:
        # Sort the envs to make the diff more stable and easier to read
        actual_envs = sorted([e for e in logs.split("\n") if not _ignore_envs(e)])
        assert actual_envs == []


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
      "cmds": ["**/dotnet"],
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
      "cmds": ["/usr/bin/dotnet"],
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
def test_library_requirements_valid_json_skips_injection(
    library_dockerfile, is_host_deny, build_library_image, assert_apm_telemetry
):
    """
    When the requirements.json file is invalid
        Then the program should be instrumented or ignored as normal
    """
    # Configure the test for the test agent
    env = ["DD_APM_RECEIVER_SOCKET=/var/run/datadog/apm.socket", "DUMMY_VAR=1"]
    cmd = ["dotnet", "app"]

    print("Using library dockerfile:")
    print(library_dockerfile)

    # Run the command and capture the output
    logs = build_library_image.run(cmd, env=env).decode().strip()

    # Should not have injected
    # Sort the envs to make the diff more stable and easier to read
    actual_envs = sorted([e for e in logs.split("\n") if not _ignore_envs(e)])
    expected_envs = ["DUMMY_VAR=1"]
    assert actual_envs == expected_envs

    if is_host_deny:
        reason = "unsupported_host_architecture_combination"
        rule = "glibc_version_not_supported"
    else:
        reason = "unsupported_command_env_argument"
        rule = "deny_rule"

    # Should not have injected
    assert_apm_telemetry(
        [
            {
                "name": "inject.skip",
                "tags": [
                    "language_name:dotnet",
                    "injector_version:unknown",
                    "platform:host",
                    "reason:" + reason,
                    "rule:" + rule,
                ],
            },
        ]
    )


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
      "cmds": ["dotnet"],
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
    cmd = ["dotnet", "app"]

    # Run the command
    build_library_image.run(cmd, env=env).decode().strip()

    # Should have injected
    assert_apm_telemetry(
        [
            {
                "name": "inject.success",
                "tags": [
                    "language_name:dotnet",
                    "injector_version:unknown",
                    "platform:host",
                ],
            },
        ]
    )


def ubuntu_nodejs_image():
    return f"""
FROM node:22.8.0-bookworm-slim
RUN apt-get update && apt-get install -y curl
{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-js-package", "5.23.0")}
"""


def assert_nodejs_injection_info(inject_info, guardrails_status):
    assert inject_info["TracerVersion"] == "5.23.0"
    assert inject_info["LanguageName"] == "nodejs"
    assert set(inject_info["InjectedEnv"]) == set(
        [
            b"DD_LOGS_INJECTION=true",
            b"DD_TAGS=_dd.injection.mode:host",
            b"NODE_OPTIONS=--require /opt/datadog-packages/datadog-apm-library-js/5.23.0/node_modules/dd-trace/init",
            b"DD_RUNTIME_METRICS_ENABLED=true",
            b"DD_INJECTION_ENABLED=tracer",
            b"DD_TRACING_ENABLED=true",
            b"DD_TELEMETRY_FORWARDER_PATH=/opt/datadog/apm/inject/process",
        ]
    )

    assert guardrails_status == {
        "LanguageVersion": "22.8.0",
        "RuntimeName": "nodejs",
        "RuntimeVersion": "22.8.0",
        "InjectionCompleted": True,
        "InjectionStatus": "complete",
        "Reason": "",
    }


def assert_dotnet_injection_info(inject_info, guardrails_status):
    assert inject_info["TracerVersion"] == "3.3.1"
    assert inject_info["LanguageName"] == "dotnet"
    assert set(inject_info["InjectedEnv"]) == {
        b"DD_DOTNET_TRACER_HOME=/opt/datadog-packages/datadog-apm-library-dotnet/3.3.1",
        b"DD_TAGS=_dd.injection.mode:host",
        b"DD_RUNTIME_METRICS_ENABLED=true",
        b"DD_TELEMETRY_FORWARDER_PATH=/opt/datadog/apm/inject/process",
        b"DD_INJECTION_ENABLED=tracer,service_name",
        b"CORECLR_PROFILER_PATH=/opt/datadog-packages/datadog-apm-library-dotnet/3.3.1/Datadog.Trace.ClrProfiler.Native.so",
        b"LD_PRELOAD=/opt/datadog-packages/datadog-apm-library-dotnet/3.3.1/continuousprofiler/Datadog.Linux.ApiWrapper.x64.so",
        b"DD_SERVICE=App",
        b"CORECLR_ENABLE_PROFILING=1",
        b"DD_TRACE_ENABLED=true",
        b"DD_LOGS_INJECTION=true",
        b"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
    }

    assert guardrails_status == {
        "LanguageVersion": "8.0.8",
        "RuntimeName": ".NET Core",
        "RuntimeVersion": "8.0.8",
        "InjectionCompleted": True,
        "InjectionStatus": "complete",
        "Reason": "",
    }


@pytest.mark.parametrize(
    ("library_dockerfile", "command", "assert_fn"),
    [
        pytest.param(
            ubuntu_nodejs_image(),
            "node -e 'setTimeout(() => {}, 10000)'",
            assert_nodejs_injection_info,
            id="simple_injection",
        ),
        pytest.param(
            dotnet_oci_profiling_enabled_image(
                tracer_version="3.3.1",
                customize_app_cmds="""
RUN echo 'using System; using System.Threading; Thread.Sleep(10000);' > Program.cs
""",
            ),
            "/out/App",
            assert_dotnet_injection_info,
            id="re_execution",
        ),
    ],
)
def test_injector_info_file(
    library_dockerfile,
    build_library_image,
    command,
    assert_fn,
):
    """
    Test that the information file we use for service discovery tracking and installer
    library update garbage collection works correctly.
    We do that by spawning a long running nodejs process in the background, and looking for the
    memfd info file in it's file descriptors.
    We then read it and assert it's content is a valid messagepack, and it contains what we expect.
    """
    logs = build_library_image.run(
        [
            "bash",
            "-c",
            f"""
            DD_APM_INSTRUMENTATION_DEBUG=true {command}  2>out.log 1>out.log &
            sleep_pid=$!
            sleep 1
            for f in $(ls -1 /proc/$sleep_pid/fd); do
                if readlink /proc/$sleep_pid/fd/$f | grep dd_process_inject_info.msgpack > /dev/null; then
                    cat /proc/$sleep_pid/fd/$f | od -A n -t x1 
                fi
            done
        """,
        ],
    )
    logs: str = logs.decode()
    output = bytes([int(i, 16) for i in logs.strip().split()])
    unpacker = msgpack.Unpacker(None, max_buffer_size=len(output))
    unpacker.feed(output)
    inject_info = unpacker.unpack()
    guardrails_status = unpacker.unpack()
    assert_fn(inject_info, guardrails_status)
