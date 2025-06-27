import pytest

from .common import (
    memfd_test_image,
)


@pytest.mark.parametrize(
    "library_dockerfile,cmd,language,language_version",
    [
        (
            memfd_test_image("node:22.17.0", "js", "/memfd:dd_inject_info"),
            "node memfd_check.js",
            "nodejs",
            "22.17.0",
        ),
        (
            memfd_test_image("php:7", "php", "/memfd:dd_inject_info"),
            "php memfd_check.php",
            "php",
            "7",
        ),
        (
            memfd_test_image("python:3.13.5", "python", "/memfd:dd_inject_info"),
            "python3 memfd_check.py",
            "python",
            "3.13.5",
        ),
        # N.B. java will output lots of warnings about stuff being wired up and we don't care,
        # but we want to see compile errors.
        (
            memfd_test_image(
                "openjdk:23-slim-bullseye", "java", "/memfd:dd_inject_info"
            ),
            "javac memfd_check.java && java -cp . memfd_check 2>/dev/null",
            "jvm",
            "",
        ),
    ],
    ids=["node", "php", "python", "java"],
)
def test_injection_metadata(
    build_library_image, cmd, language, language_version, test_agent
):
    logs, stderr = build_library_image.run(["bash", "-c", cmd])
    assert stderr == ""
    assert logs != ""

    # Fetch events.
    events = test_agent.wait_for_num_telemetry_event("injection-metadata", 2)
    assert len(events) == 2
    events = sorted(events, key=lambda e: e["payload"]["timestamp_millis"])

    # Ensure we have an event for the injector.
    assert events[0]["payload"]["component"] == "injector"

    # Ensure we have an event for the tracer.
    assert events[1]["payload"]["component"] == language
