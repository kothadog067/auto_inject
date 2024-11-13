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
            "export DD_APM_INSTRUMENTATION_DEBUG=true ; gem; babeljs-external-helpers; pydoc3;",
        ]
    )
    stderr.splitlines()
    deny_reasons = [
        '"match":"/usr/bin/gem"', #!/usr/bin/env ruby
        '"match":"/usr/bin/babeljs-external-helpers"', #!/usr/bin/env node
        '"match":"/usr/bin/pydoc3"', #!/usr/bin/python3.11
        ]
    for line in stderr.splitlines():
        if '"reason":"shebang in system dir"' not in line:
            continue
        for deny_reason in deny_reasons:
            if deny_reason in line:
                deny_reasons.remove(deny_reason)
    assert len(deny_reasons) == 0, "Not all deny reasons found in stderr: {}".format(stderr)
