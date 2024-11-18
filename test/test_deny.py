import pytest

from .common import parse_docker_base_image

def debian_multi():
    return """
FROM debian:12.8
RUN apt-get update && apt-get install -y nodejs npm ruby python3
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
    stderr.splitlines()
    deny_reasons = [
        '"match":"/usr/bin/ls"',
        '"match":"/usr/sbin/useradd"',
        '"match":"/usr/bin/whoami"',
        ]
    for line in stderr.splitlines():
        if '"reason":"executable in system dir"' not in line:
            continue
        for deny_reason in deny_reasons:
            if deny_reason in line:
                deny_reasons.remove(deny_reason)
    assert len(deny_reasons) == 0, "Not all deny reasons found in stderr: {}".format(stderr)

@pytest.mark.parametrize(
    "library_dockerfile", [debian_multi()], ids=parse_docker_base_image
)
def test_deny_debian_shebang(build_library_image, library_dockerfile):
    _, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "export DD_APM_INSTRUMENTATION_DEBUG=true ; gem; babeljs-external-helpers; pydoc3; DD_INJECT_FORCE=true gem",
        ]
    )
    stderr.splitlines()
    deny_reasons = [
        '"match":"/usr/bin/gem"', #!/usr/bin/env ruby
        '"match":"/usr/bin/babeljs-external-helpers"', #!/usr/bin/env node
        '"match":"/usr/bin/pydoc3"', #!/usr/bin/python3.11
        ]
    split_stderr = stderr.splitlines()
    for line in split_stderr:
        if '"reason":"shebang in system dir"' not in line:
            continue
        for deny_reason in deny_reasons:
            if deny_reason in line:
                deny_reasons.remove(deny_reason)
    assert len(deny_reasons) == 0, "Not all deny reasons found in stderr: {}".format(stderr)

    for i, line in enumerate(split_stderr):
        if "node processor matched" not in line:
            continue
        assert "/usr/bin/gem" in line[i-1]
        return

def alpine_dont_ignore():
    return """
FROM alpine:3.20
RUN apk add py3-gunicorn py3-flask py3-django uvicorn py3-celery
RUN apk add py3-scrapy --repository https://dl-cdn.alpinelinux.org/alpine/edge/testing/
"""

@pytest.mark.parametrize(
    "library_dockerfile", [alpine_dont_ignore()], ids=parse_docker_base_image
)
def test_python_allowed_shebang(build_library_image, library_dockerfile):
    _, stderr = build_library_image.run(
        [
            "ash",
            "-c",
            "export LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so; export DD_APM_INSTRUMENTATION_DEBUG=true; flask; gunicorn; uvicorn; django-admin; celery; scrapy",
        ]
    )
    stderr.splitlines()
    to_instrument = [
        '/usr/bin/flask',
        '/usr/bin/gunicorn',
        '/usr/bin/uvicorn',
        '/usr/bin/django-admin',
        '/usr/bin/celery',
        '/usr/bin/scrapy',
        ]
    split_stderr = stderr.splitlines()
    for i, line in enumerate(split_stderr):
        if "python processor matched" not in line:
            continue
        for path in to_instrument:
            if path in split_stderr[i-1]:
                to_instrument.remove(path)
                break
    assert len(to_instrument) == 0, "Not all instrumentations found in stderr: {}".format(stderr)


def ubuntu_ruby_dont_ignore():
    return """
FROM ubuntu:24.10
RUN apt-get update
RUN apt-get install -y ruby-bundler puma unicorn rainbows thin ruby-sidekiq passenger
"""
@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_ruby_dont_ignore()], ids=parse_docker_base_image
)
def test_ruby_allowed_shebang(build_library_image, library_dockerfile):
    _, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "export DD_APM_INSTRUMENTATION_DEBUG=true; bundle --version; bundler --version; puma fail; unicorn fail; unicorn_rails fail; rainbows fail; thin fail; sidekiq fail; passenger fail",
        ]
    )
    stderr.splitlines()
    to_instrument = [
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
    split_stderr = stderr.splitlines()
    for i, line in enumerate(split_stderr):
        if "ruby processor matched" not in line:
            continue
        for path in to_instrument:
            if path in split_stderr[i-1]:
                to_instrument.remove(path)
                break
    assert len(to_instrument) == 0, "Not all instrumentations found in stderr: {}".format(stderr)
