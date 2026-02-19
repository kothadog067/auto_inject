import pytest

from .common import (
    language_test_image,
)


@pytest.mark.parametrize(
    "library_dockerfile",
    [language_test_image("python:3", "python")],
    ids=["python"],
)
def test_proc_vmstat_available(build_library_image):
    logs, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "python3 -c \"with open('/proc/vmstat') as f: print(f.read())\"",
        ]
    )
    assert "nr_free_pages" in logs
    assert stderr == ""
