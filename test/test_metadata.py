import pytest
import json

from .common import (
    memfd_test_image,
)


@pytest.mark.parametrize(
    "library_dockerfile,cmd,language,language_version",
    [
        (
            memfd_test_image("node:22", "js", "/memfd:dd_inject_info"),
            "node memfd_check.js",
            "nodejs",
            "22.16.0",
        ),
        (
            memfd_test_image("php:7", "php", "/memfd:dd_inject_info"),
            "php memfd_check.php",
            "php",
            "7",
        ),
        (
            memfd_test_image("ruby:3", "ruby", "/memfd:dd_inject_info"),
            "ruby memfd_check.rb",
            "ruby",
            "3.4.4",
        ),
        (
            memfd_test_image("python:3", "python", "/memfd:dd_inject_info"),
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
    ids=["node", "php", "ruby", "python", "java"],
)
def test_metadata(build_library_image, cmd, language, language_version):
    logs, stderr = build_library_image.run(["bash", "-c", cmd])
    assert stderr == ""

    try:
        data = json.loads(logs)
    except json.JSONDecodeError as e:
        pytest.fail(f"Failed to decode JSON from logs: {e}, logs: '{logs}'")

    assert data["runtime_id"] is not None
    assert data["language_name"] == language
    assert data["language_version"] == language_version

    if language == "jvm":
        assert data["command_line"] is not None
    else:
        assert data["command_line"] == cmd
