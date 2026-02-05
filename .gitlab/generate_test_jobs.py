#!/usr/bin/env python3
"""
Generate GitLab CI jobs for running pytest tests in parallel.

This script discovers test files and generates two GitLab CI YAML configurations
— one for Linux tests and one for Windows tests — each with one job per test file
per architecture. The outputs are intended to be used as child pipelines triggered
from the main .gitlab-ci.yml.

Usage:
    python3 .gitlab/generate_test_jobs.py
"""

import glob
import os

import yaml


def discover_linux_tests() -> list[str]:
    """Discover Linux test files."""
    pattern = "test/test_*.py"
    tests = sorted(glob.glob(pattern))
    return [os.path.basename(f) for f in tests]


def discover_windows_tests() -> list[str]:
    """Discover Windows test files."""
    pattern = "test/windows/test_*.py"
    tests = sorted(glob.glob(pattern))
    return [os.path.basename(f) for f in tests]


def test_name_from_file(filename: str) -> str:
    """Extract test name from filename (e.g., test_injector.py -> injector)."""
    return filename.replace("test_", "").replace(".py", "")


def generate_linux_template() -> dict:
    """Generate the Linux integration test template."""
    return {
        "image": "${DOCKER_REGISTRY}/docker:27.3.1",
        "stage": "test",
        "variables": {
            "DOCKER_LOOPBACK_SIZE": "80G",
            "DOCKER_LOOPBACK_PATH": "",
        },
        "script": [
            "apt update 1> /dev/null && apt install -y python3 python3-pip python3-venv 1> /dev/null",
            "python3 -m venv venv && source venv/bin/activate",
            "python3 -m pip install -r requirements.txt 1> /dev/null",
            "pytest -vvs test/${TEST_FILE} --ignore=test/windows",
        ],
    }


def generate_windows_template() -> dict:
    """Generate the Windows integration test template."""
    return {
        "stage": "test",
        "tags": ["windows-v2:2022"],
        "id_tokens": {
            "CI_IDENTITY_GITLAB_JWT": {
                "aud": "https://vault.us1.ddbuild.io",
            },
        },
        "variables": {
            "TEST_IMAGE_TAG": "test-windows-amd64",
            "CI_IDENTITY_ROLE_NAME_OVERRIDE": "windows-ci-tmp-gitlab-id-token-auto_inject-all-refs",
        },
        # Download artifacts from parent pipeline
        "needs": [
            {
                "pipeline": "$PARENT_PIPELINE_ID",
                "job": "build-library-windows: [x64]",
                "artifacts": True,
            },
            {
                "pipeline": "$PARENT_PIPELINE_ID",
                "job": "build-library-windows: [x86]",
                "artifacts": True,
            },
        ],
        "script": [
            'docker build --build-arg BASE_IMAGE=$env:DOCKER_WINDOWS_BUILD_IMAGE --tag $env:TEST_IMAGE_TAG --file "test/windows/Dockerfile-${ARCH}" test/windows/',
            """$testParams = @{
  Arch = $ARCH
  Image = $TEST_IMAGE_TAG
  Cmd = @(
    "pip install -r requirements-windows.txt",
    "pytest test\\windows\\${TEST_FILE} --arch $ARCH --confcutdir=test\\windows --dll-path C:\\workspace\\dist-${ARCH}\\bin\\ddinjector_${ARCH}.dll --detour-injector C:\\workspace\\dist-${ARCH}\\bin\\runWithDll.exe"
  )
}""",
            ".\\.gitlab\\RunInDocker.ps1 @testParams",
            "if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }",
        ],
    }


def generate_linux_job(test_file: str, arch: str, tag: str) -> dict:
    """Generate a single Linux integration test job."""
    return {
        "extends": ".linux-integration-test-template",
        "tags": [tag],
        "variables": {
            "TEST_FILE": test_file,
        },
    }


def generate_windows_job(test_file: str, arch: str) -> dict:
    """Generate a single Windows integration test job."""
    return {
        "extends": ".windows-integration-test-template",
        "variables": {
            "TEST_FILE": test_file,
            "ARCH": arch,
        },
    }


def generate_linux_pipeline() -> dict:
    """Generate the Linux child pipeline configuration."""
    linux_tests = discover_linux_tests()

    pipeline = {
        "stages": ["test"],
        ".linux-integration-test-template": generate_linux_template(),
    }

    linux_archs = [
        ("amd64", "docker-in-docker:amd64"),
        ("arm64", "docker-in-docker:arm64"),
    ]

    for test_file in linux_tests:
        test_name = test_name_from_file(test_file)
        for arch, tag in linux_archs:
            job_name = f"integration-test-{test_name}-{arch}"
            pipeline[job_name] = generate_linux_job(test_file, arch, tag)

    return pipeline


def generate_windows_pipeline() -> dict:
    """Generate the Windows child pipeline configuration."""
    windows_tests = discover_windows_tests()

    pipeline = {
        "stages": ["test"],
        ".windows-integration-test-template": generate_windows_template(),
    }

    windows_archs = ["x64", "x86"]

    for test_file in windows_tests:
        test_name = test_name_from_file(test_file)
        for arch in windows_archs:
            job_name = f"windows-integration-test-{test_name}-{arch}"
            pipeline[job_name] = generate_windows_job(test_file, arch)

    return pipeline


def main():
    linux_pipeline = generate_linux_pipeline()
    windows_pipeline = generate_windows_pipeline()

    with open("generated-linux-tests.yml", "w") as f:
        yaml.dump(linux_pipeline, f, default_flow_style=False, sort_keys=False)

    with open("generated-windows-tests.yml", "w") as f:
        yaml.dump(windows_pipeline, f, default_flow_style=False, sort_keys=False)

    print("Generated generated-linux-tests.yml and generated-windows-tests.yml")


if __name__ == "__main__":
    main()
