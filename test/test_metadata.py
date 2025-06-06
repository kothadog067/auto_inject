import pytest
import json

from .common import (
    memfd_test_image,
)


@pytest.mark.parametrize(
    "library_dockerfile,cmd,language",
    [
        (
            memfd_test_image("node:22", "js", "/memfd:dd_inject_info"),
            "node memfd_check.js",
            "nodejs",
        ),
        (
            memfd_test_image("php:7", "php", "/memfd:dd_inject_info"),
            "php memfd_check.php",
            "php",
        ),
        (
            memfd_test_image("ruby:3", "ruby", "/memfd:dd_inject_info"),
            "ruby memfd_check.rb",
            "ruby",
        ),
        (
            memfd_test_image("python:3", "python", "/memfd:dd_inject_info"),
            "python3 memfd_check.py",
            "python",
        ),
        # N.B. java will output lots of warnings about stuff being wired up and we don't care,
        # but we want to see compile errors.
        (
            memfd_test_image(
                "openjdk:23-slim-bullseye", "java", "/memfd:dd_inject_info"
            ),
            "javac memfd_check.java && java -cp . memfd_check 2>/dev/null",
            "jvm",
        ),
    ],
    ids=["node", "php", "ruby", "python", "java"],
)
def test_metadata(build_library_image, cmd, language):
    logs, stderr = build_library_image.run(["bash", "-c", cmd])
    assert stderr == ""

    try:
        data = json.loads(logs)
    except json.JSONDecodeError as e:
        pytest.fail(f"Failed to decode JSON from logs: {e}, logs: '{logs}'")

    assert data["runtime_id"] is not None
