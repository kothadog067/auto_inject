import pytest
import json

from .common import (
    language_test_image,
)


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
    ],
    ids=["node", "php", "ruby", "python", "java"],
)
def test_memfd_info(build_library_image, cmd, language, language_version):
    logs, stderr = build_library_image.run(["bash", "-c", cmd + "; sleep 1"])

    # dd-trace-py 3.12 is broken, see https://github.com/DataDog/dd-trace-py/pull/14421
    if language == "python":
        logs = "\n".join(
            line for line in logs.splitlines() if not line.startswith("Failed to ")
        )

    assert stderr == ""

    try:
        data = json.loads(logs)
    except json.JSONDecodeError as e:
        pytest.fail(f"Failed to decode JSON from logs: {e}, logs: '{logs}'")

    assert data["runtime_id"] is not None
    assert data["language_name"] == language
    assert language_version in data["language_version"]
