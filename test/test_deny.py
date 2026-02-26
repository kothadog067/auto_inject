import pytest
import re

from .common import parse_docker_base_image, get_registry
from collections import defaultdict


def extract_pid(line):
    match = re.search(r"datadog_preload_hook\[([0-9]+)\]", line)
    return match.group(1) if match else None


def denied_by_workload_selection(language, entrypoint_paths, stderr):
    pid_logs = defaultdict(
        lambda: {
            "language_detected": False,
            "entrypoint_matched": False,
            "injection_denied": False,
        }
    )

    for line in stderr.splitlines():
        pid = extract_pid(line)
        if not pid:
            continue

        # check for language detection
        if f"detected language: '{language}'" in line:
            pid_logs[pid]["language_detected"] = True

        # check for entrypoint file match
        elif (
            "RUNTIME_ENTRY_POINT_FILE" in line
            and "EVAL_RESULT_TRUE" in line
            and any(path in line for path in entrypoint_paths)
        ):
            pid_logs[pid]["entrypoint_matched"] = True

        # check that workload selection denied injection
        elif "Workload selection denied injection" in line:
            pid_logs[pid]["injection_denied"] = True

    matching_pids = [
        pid
        for pid, log in pid_logs.items()
        if log["language_detected"]
        and log["entrypoint_matched"]
        and log["injection_denied"]
    ]

    assert len(matching_pids) == 1, "expected 1 PID with all conditions, got {}".format(
        len(matching_pids)
    )


def matched(language, paths, stderr):
    split_stderr = stderr.splitlines()
    lang_matched = "{} processor matched".format(language)
    for i, line in enumerate(split_stderr):
        if lang_matched not in line:
            continue
        for path in paths:
            if (
                path in split_stderr[i - 2] + split_stderr[i - 1]
            ):  # Path is expected to be in the preceding 1-2 lines
                paths.remove(path)
                break
    assert len(paths) == 0, "Not all instrumentations found in stderr: {}".format(
        stderr
    )


def denied(file_type, paths, stderr):
    assert "go process exit status: 0" in stderr

    split_stderr = stderr.splitlines()
    deny_msg = "{}".format(file_type)
    for i, line in enumerate(split_stderr):
        if deny_msg not in line:
            continue
        for path in paths:
            if path in split_stderr[i]:
                paths.remove(path)
                break
    assert len(paths) == 0, "Not all deny reasons found in stderr: {}".format(stderr)


def debian_multi():
    return f"""
FROM {get_registry()}/debian:12.8
RUN apt-get update && apt-get install -y ruby python3
"""


@pytest.mark.parametrize(
    "library_dockerfile", [debian_multi()], ids=parse_docker_base_image
)
def test_deny_debian_bin(build_library_image, library_dockerfile):
    _, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "export DD_APM_INSTRUMENTATION_DEBUG=true ; ls ; /sbin/useradd ; /bin/whoami",
        ]
    )
    paths = [
        "/usr/bin/ls",
        "/usr/sbin/useradd",
        "/usr/bin/whoami",
    ]
    denied("no language matched", paths, stderr)


@pytest.mark.parametrize(
    "library_dockerfile", [debian_multi()], ids=parse_docker_base_image
)
def test_deny_debian_system_entrypoint(build_library_image, library_dockerfile):
    _, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "export DD_APM_INSTRUMENTATION_DEBUG=true; pydoc3",
        ]
    )
    paths = [
        "/usr/bin/pydoc3",  #!/usr/bin/python3.11
    ]
    denied_by_workload_selection("python", paths, stderr)


def alpine_dont_ignore():
    return f"""
FROM {get_registry()}/alpine:3.20
RUN apk add py3-gunicorn py3-flask py3-django uvicorn py3-celery
RUN apk add py3-scrapy --repository https://dl-cdn.alpinelinux.org/alpine/edge/testing/
"""


@pytest.mark.parametrize(
    "library_dockerfile", [alpine_dont_ignore()], ids=parse_docker_base_image
)
def test_deny_python_allowed_shebang(build_library_image, library_dockerfile):
    _, stderr = build_library_image.run(
        [
            "ash",
            "-c",
            "export LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so; export DD_APM_INSTRUMENTATION_DEBUG=true; flask; gunicorn; uvicorn; django-admin; celery; scrapy",
        ]
    )
    to_instrument = [
        "/usr/bin/flask",
        "/usr/bin/gunicorn",
        "/usr/bin/uvicorn",
        "/usr/bin/django-admin",
        "/usr/bin/celery",
        "/usr/bin/scrapy",
    ]
    matched("python", to_instrument, stderr)


def ubuntu_ruby_dont_ignore():
    return f"""
FROM {get_registry()}/ubuntu:24.04
RUN apt-get update
RUN apt-get install -y ruby-bundler puma unicorn rainbows thin ruby-sidekiq passenger
"""


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_ruby_dont_ignore()], ids=parse_docker_base_image
)
def test_deny_ruby_allowed_shebang(build_library_image, library_dockerfile):
    _, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "export DD_APM_INSTRUMENTATION_DEBUG=true; bundle --version; bundler --version; puma fail; unicorn fail; unicorn_rails fail; rainbows fail; thin fail; sidekiq fail; passenger fail",
        ]
    )
    match_paths = [
        "/usr/bin/bundle",
        "/usr/bin/bundler",
        "/usr/bin/puma",
        "/usr/bin/unicorn",
        "/usr/bin/unicorn_rails",
        "/usr/bin/rainbows",
        "/usr/bin/thin",
        "/usr/bin/sidekiq",
        "/usr/bin/passenger",
    ]
    matched("ruby", match_paths, stderr)


def chain_paths(val):
    if isinstance(val, list):
        return " ".join(val)
    return val


@pytest.mark.parametrize(
    "library_dockerfile, denied_paths",
    [
        (f"FROM {get_registry()}/centos:centos7", ["/usr/bin/yum"]),
        (f"FROM {get_registry()}/centos:centos8", ["/usr/bin/yum"]),
    ],
    ids=chain_paths,
)
def test_deny_centos_usr_bin_entrypoint(
    build_library_image, library_dockerfile, denied_paths
):
    _, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "export DD_APM_INSTRUMENTATION_DEBUG=true ; yum --version; ls",
        ]
    )
    denied_by_workload_selection("python", denied_paths, stderr)
