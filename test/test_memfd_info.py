import pytest
import json

from .common import (
    DATADOG_INSTALLER_UBUNTU,
    get_registry,
    language_test_image,
)

GO_IMAGE_VERSION = "1.25.6"


def golang_cgo_test_image():
    return f"""
FROM {get_registry()}/golang:{GO_IMAGE_VERSION}
{DATADOG_INSTALLER_UBUNTU}
RUN apt-get update && apt-get install -y gcc libc6-dev
ENV MEMFD_FILENAME "/memfd:dd_inject_info"
WORKDIR /test_case
COPY ./test/scripts/memfd_check.go .
RUN CGO_ENABLED=1 go build -o /usr/local/bin/memfd_check_go ./memfd_check.go
"""


@pytest.mark.parametrize(
    "library_dockerfile,cmd,language,language_version",
    [
        (
            language_test_image("node:22.17.0", "js", "/memfd:dd_inject_info"),
            "node memfd_check.js",
            "nodejs",
            "22.17.0",
        ),
        (
            language_test_image("php:7", "php", "/memfd:dd_inject_info"),
            "php memfd_check.php",
            "php",
            "7",
        ),
        (
            language_test_image("ruby:3.4.4", "ruby", "/memfd:dd_inject_info"),
            "ruby memfd_check.rb",
            "ruby",
            "3.4.4",
        ),
        (
            language_test_image("python:3.13.5", "python", "/memfd:dd_inject_info"),
            "python3 memfd_check.py",
            "python",
            "3.13.5",
        ),
        # N.B. java will output lots of warnings about stuff being wired up and we don't care,
        # but we want to see compile errors.
        (
            language_test_image(
                "eclipse-temurin:23-jdk", "java", "/memfd:dd_inject_info"
            ),
            "java -cp . memfd_check 2>/dev/null",
            "jvm",
            "23.0.2",
        ),
        (
            golang_cgo_test_image(),
            "/usr/local/bin/memfd_check_go",
            "go",
            "1.25",
        ),
    ],
    ids=["node", "php", "ruby", "python", "java", "go"],
)
def test_memfd_info(build_library_image, cmd, language, language_version):
    logs, _ = build_library_image.run(["bash", "-c", cmd + "; sleep 1"])

    # dd-trace-py 3.12 is broken, see https://github.com/DataDog/dd-trace-py/pull/14421
    if language == "python":
        logs = "\n".join(
            line for line in logs.splitlines() if not line.startswith("Failed to ")
        )

    try:
        data = json.loads(logs)
    except json.JSONDecodeError as e:
        pytest.fail(f"Failed to decode JSON from logs: {e}, logs: '{logs}'")

    assert data["runtime_id"] is not None
    assert data["language_name"] == language
    assert language_version in data["language_version"]


@pytest.mark.parametrize(
    "library_dockerfile",
    [golang_cgo_test_image()],
    ids=["go"],
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_go_memfd_info_telemetry(
    build_library_image,
    _test_agent,
    new_injection_mode,
):
    _test_agent.clear()

    logs, _ = build_library_image.run(
        ["bash", "-c", "/usr/local/bin/memfd_check_go; sleep 1"],
        env=[
            "DD_APM_RECEIVER_SOCKET=/var/run/datadog/apm.socket",
            "DD_NEW_INJECTION_MODE=1"
            if new_injection_mode
            else "DD_NEW_INJECTION_MODE=0",
        ],
    )

    try:
        data = json.loads(logs)
    except json.JSONDecodeError as e:
        pytest.fail(f"Failed to decode JSON from logs: {e}, logs: '{logs}'")

    assert data["language_name"] == "go"
    assert "1.25" in data["language_version"]

    _test_agent.wait_for_telemetry_event("generate-metrics")
    events = [
        e
        for e in _test_agent.telemetry(clear=False)
        if e["request_type"] == "generate-metrics"
    ]

    found_success = False
    found_detected = False
    for event in events:
        if event["application"]["language_name"] != "go":
            continue
        if event["application"]["language_version"] != GO_IMAGE_VERSION:
            continue

        for series in event["payload"]["series"]:
            if series["metric"] == "inject.success":
                found_success = True
            if series["metric"] == "inject.detected":
                found_detected = True

    assert found_success
    assert not found_detected
