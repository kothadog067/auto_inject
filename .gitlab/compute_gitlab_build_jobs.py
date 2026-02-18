#!/usr/bin/env python
# The script will create a gitlab-ci-build.yml file with the correct INJECT_VERSION value to be used in the build pipeline:
# - If the INJECT_VERSION is not available, the script will create the gitlab-ci-build.yml file with the default INJECT_VERSION value.
# - If the INJECT_VERSION is available, the script will create the gitlab-ci-build.yml file with the INJECT_VERSION value.
import os
import sys
import hashlib
import subprocess


def get_latest_release_tag() -> str:
    _ = subprocess.run("git fetch --depth=500", shell=True, capture_output=True)
    p = subprocess.run(
        "git tag --sort=creatordate --merged=main", shell=True, capture_output=True
    )
    stdout = p.stdout.decode().split()
    return stdout[-1]


def compute_SHA256(branch: str) -> str:
    return hashlib.sha256(branch.encode()).hexdigest()


def generate_version(
    ci: str, monotonic_id: str, git_ref: str, git_commit_sha: str
) -> str:
    """
    The version is composed by a set component values:
      - PRE is `dev` to denote being a development version and act as a categorizer.
      - BUILD starts with git branch sha for grouping, prefixed by `b`.
      - BUILD has CI run id for traceability, prefixed by `gha` or `glci` for identification.
      - BUILD has commit next for traceability, prefixed git-describe style by `g` for identification.
    """
    latest_tag = get_latest_release_tag()

    branch = git_ref.replace("refs/heads/", "")
    print(f"git_branch={branch}")
    branch_hash = compute_SHA256(branch)[:6]
    print(f"git_branch_hash={branch_hash}")
    short_hash = git_commit_sha[:8]
    print(f"git_short_sha={short_hash}")

    build = f"b{branch_hash}.{ci}{monotonic_id}.g{short_hash}"
    print(f"BUILD={build}")
    version = f"{latest_tag}-dev.{build}"
    print(f"INJECT_VERSION calculated value: {version}")

    return version


def get_ci_env(key: str) -> str:
    value = os.environ[key]
    print(f"{key}={value}")
    return value


def generate_version_from_gitlab() -> str:
    print("Generating version")
    ci_job_id = get_ci_env("CI_JOB_ID")
    ci_commit_ref_name = get_ci_env("CI_COMMIT_REF_NAME")
    ci_commit_sha = get_ci_env("CI_COMMIT_SHA")
    return generate_version("glci", ci_job_id, ci_commit_ref_name, ci_commit_sha)


def get_current_branch() -> str:
    out = subprocess.run(
        "git rev-parse --abbrev-ref HEAD",
        shell=True,
        capture_output=True,
        universal_newlines=True,
    )
    return out.stdout


def get_current_commit_sha() -> str:
    out = subprocess.run(
        "git rev-parse HEAD", shell=True, capture_output=True, universal_newlines=True
    )
    return out.stdout


def generate_version_from_local() -> str:
    import time

    ts = str(time.time())
    branch = get_current_branch()
    commit_sha = get_current_commit_sha()
    return generate_version("locl", ts, branch, commit_sha)


def main():
    if os.environ.get("CI"):
        # CI Context
        version = os.environ.get("CI_COMMIT_TAG", None)
        if not version:
            version = generate_version_from_gitlab()
    else:
        # Local dev
        version = generate_version_from_local()

    if version.startswith("v"):
        version = version[1:]

    print(f"INJECT_VERSION={version}")

    if out := os.environ.get("OUTPUT_FILE", None):
        with open(out, "w") as f:
            f.write(f"INJECT_VERSION={version}")

    return 0


if __name__ == "__main__":
    sys.exit(main())
