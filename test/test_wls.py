import pytest
import os

from .common import (
    oci_package_language,
    parse_docker_base_image,
    DATADOG_INSTALLER_UBUNTU,
)


def python_library_version():
    """
    Get the Python library version for telemetry assertions.

    Can be overridden via DD_TRACE_PY_VERSION environment variable.
    See test_python.py for full documentation.

    Returns:
        str: Expected Python tracer version for test assertions
    """
    return os.environ.get("DD_TRACE_PY_VERSION", "2.12.2")


def get_dockerfile_with_policy(policy_src):
    # Build COPY/RUN blocks (single or multiple)
    if isinstance(policy_src, (list, tuple)):
        items = []
        for item in policy_src:
            if isinstance(item, dict):
                js, tgt = item["json_src"], item["policy_target"]
            else:
                js, tgt = item  # allow tuple (json_src, policy_target)
            items.append((js, tgt))

        copy_lines = "\n".join(f"COPY {js} {os.path.basename(js)}" for js, _ in items)
        compile_lines = "\n".join(
            f"RUN ./dd-compile-policy --input-file {os.path.basename(js)} --output-file {tgt}"
            for js, tgt in items
        )
        copies_and_runs = f"{copy_lines}\n{compile_lines}"
    else:
        # Original single-policy behavior
        copies_and_runs = (
            f"COPY {policy_src} .\n"
            f"RUN ./dd-compile-policy --input-file {os.path.basename(policy_src)} "
            f"--output-file /etc/datadog-agent/user-wls-policy.bin"
        )

    return f"""
FROM ubuntu:22.04
RUN apt-get update && apt-get install -y curl python3 wget
{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-python-package", python_library_version())}
ARG TARGETARCH
RUN echo "Running on: '$TARGETARCH'"
RUN curl -L -o dd-compile-policy-linux-$TARGETARCH.tar.gz https://github.com/DataDog/dd-policy-engine/releases/latest/download/dd-compile-policy-linux-$TARGETARCH.tar.gz && tar -xvf ./dd-compile-policy-linux-$TARGETARCH.tar.gz
{copies_and_runs}
RUN mkdir -p /opt/datadog && \
    cp "$(readlink -f "$(command -v python3)")" /opt/datadog/python-allow && \
    cp "$(readlink -f "$(command -v python3)")" /opt/datadog/python-deny
""".lstrip()


BLOCK_PYTHON_POLICY = "./test/workload_selection/block_python.json"
OVERRIDE_ALLOW_PYTHON_POLICY = (
    "./test/workload_selection/override_allow_python-allow.json"
)
BLOCK_UBUNTU = "./test/workload_selection/block_ubuntu.json"
ALLOW_PYTHON = "./test/workload_selection/allow_python.json"
ALLOW_PYTHON_AND_UNBLOCK_UBUNTU = (
    "./test/workload_selection/unblock_ubuntu_allow_pyhon.json"
)

BREAK_THE_GLASS_POLICY = "/etc/datadog-agent/user-wls-policy.bin"
RC_POLICY = "/etc/datadog-agent/managed/rc-orgwide-wls-policy.bin"


def assert_wls_result(stderr, expect_denied):
    s = stderr.decode() if isinstance(stderr, bytes) else stderr
    teardown = s.lower().find("workload selection teardown done!")
    sub = s[:teardown] if teardown != -1 else s
    lines = [line for line in sub.splitlines() if "workload selection " in line.lower()]
    assert lines, f"No 'Workload selection' line found\n{s}"
    last = lines[-1].lower()
    expected = "denied" if expect_denied else "allowed"
    assert expected in last, (
        f"Expected '{expected}' in last line:\n{last}\n\nFull stderr:\n{s}"
    )


@pytest.mark.parametrize(
    "library_dockerfile, cmd, expect_denied",
    [
        pytest.param(
            get_dockerfile_with_policy(
                [
                    {
                        "json_src": BLOCK_PYTHON_POLICY,
                        "policy_target": BREAK_THE_GLASS_POLICY,
                    }
                ]
            ),
            [
                "bash",
                "-c",
                "DD_APM_INSTRUMENTATION_DEBUG=true python3 -c 'import ddtrace'",
            ],
            True,
            id="block python - override using break-glass",
        ),
        pytest.param(
            get_dockerfile_with_policy(
                [
                    {
                        "json_src": OVERRIDE_ALLOW_PYTHON_POLICY,
                        "policy_target": BREAK_THE_GLASS_POLICY,
                    }
                ]
            ),
            [
                "bash",
                "-c",
                "DD_APM_INSTRUMENTATION_DEBUG=true /opt/datadog/python-deny -c 'import ddtrace'",
            ],
            True,
            id="allow python in not allowed path - override using break-glass ",
        ),
        pytest.param(
            get_dockerfile_with_policy(
                [
                    {
                        "json_src": OVERRIDE_ALLOW_PYTHON_POLICY,
                        "policy_target": BREAK_THE_GLASS_POLICY,
                    }
                ]
            ),
            [
                "bash",
                "-c",
                "DD_APM_INSTRUMENTATION_DEBUG=true /opt/datadog/python-allow -c 'import ddtrace'",
            ],
            False,
            id="Override hardcoded using break-glass by allowing every python-allow binaries",
        ),
        pytest.param(
            get_dockerfile_with_policy(
                [
                    # break-glass
                    {
                        "json_src": BLOCK_UBUNTU,
                        "policy_target": BREAK_THE_GLASS_POLICY,
                    }
                ]
            ),
            [
                "bash",
                "-c",
                "DD_APM_INSTRUMENTATION_DEBUG=true /opt/datadog/python-allow -c 'import ddtrace'",
            ],
            True,
            id="break-the-glass denies everything on ubuntu!",
        ),
        pytest.param(
            get_dockerfile_with_policy(
                [
                    # break-glass
                    {
                        "json_src": BLOCK_UBUNTU,
                        "policy_target": BREAK_THE_GLASS_POLICY,
                    },
                    # RC
                    {
                        "json_src": ALLOW_PYTHON,
                        "policy_target": RC_POLICY,
                    },
                ]
            ),
            [
                "bash",
                "-c",
                "DD_APM_INSTRUMENTATION_DEBUG=true /opt/datadog/python-allow -c 'import ddtrace'",
            ],
            False,
            id="override break-glass with RC evaluating params that are not available at the same moment",
        ),
        pytest.param(
            get_dockerfile_with_policy(
                [
                    # break-glass
                    {
                        "json_src": BLOCK_UBUNTU,
                        "policy_target": BREAK_THE_GLASS_POLICY,
                    },
                    # RC
                    {
                        "json_src": ALLOW_PYTHON_AND_UNBLOCK_UBUNTU,
                        "policy_target": RC_POLICY,
                    },
                ]
            ),
            [
                "bash",
                "-c",
                "DD_APM_INSTRUMENTATION_DEBUG=true /opt/datadog/python-allow -c 'import ddtrace'",
            ],
            False,
            id="succeed to override break-glass with RC evaluating the same param and also allowing python",
        ),
    ],
    ids=parse_docker_base_image,
)
def test_wls_python_NOT_injected(
    build_library_image, library_dockerfile, cmd, expect_denied
):
    stdout, stderr = build_library_image.run(cmd)

    print(stdout)
    print(stderr)

    assert_wls_result(stderr, expect_denied)

    assert stdout == ""
