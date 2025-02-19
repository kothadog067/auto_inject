import pytest

from .common import (
    parse_docker_base_image,
    oci_package_language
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
FROM debian:12.8
RUN apt-get update && apt-get install -y ruby python3 curl
RUN DD_INSTALLER=true DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
{oci_package_language("apm-library-ruby-package", "latest")}
{oci_package_language("apm-library-python-package", "latest")}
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
def test_deny_debian_shebang(build_library_image, library_dockerfile):
    _, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "export DD_APM_INSTRUMENTATION_DEBUG=true; gem; pydoc3; DD_INJECT_FORCE=true gem",
        ]
    )
    paths = [
        "/usr/bin/gem",  #!/usr/bin/env ruby
        "/usr/bin/pydoc3.11",  #!/usr/bin/python3.11
    ]
    denied("shebang", paths, stderr)


def alpine_dont_ignore():
    return f"""
FROM alpine:3.20
RUN apk add py3-gunicorn py3-flask py3-django uvicorn py3-celery
RUN apk add py3-scrapy --repository https://dl-cdn.alpinelinux.org/alpine/edge/testing/
RUN DD_INSTALLER=true DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
{oci_package_language("apm-library-ruby-package", "latest")}
{oci_package_language("apm-library-python-package", "latest")}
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
FROM ubuntu:24.10
RUN apt-get update
RUN apt-get install -y ruby-bundler puma unicorn rainbows thin ruby-sidekiq passenger curl
RUN DD_INSTALLER=true DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
{oci_package_language("apm-library-ruby-package", "latest")}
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


def centos_yum():
    return f"""
FROM centos:latest
RUN DD_INSTALLER=true DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
{oci_package_language("apm-library-python-package", "latest")}
"""


@pytest.mark.parametrize(
    "library_dockerfile", [centos_yum()], ids=parse_docker_base_image
)
def test_deny_centos_shebang(build_library_image, library_dockerfile):
    _, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "export DD_APM_INSTRUMENTATION_DEBUG=true ; yum --version; ls",
        ]
    )
    denied_paths = [
        "/usr/bin/dnf-3",
    ]
    denied("shebang", denied_paths, stderr)
