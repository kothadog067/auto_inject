#!/usr/bin/env python
"""
Script to download all required wheels (including dependencies) of the ddtrace
Python package for relevant Python versions (+ abis), C library platforms and
architectures.

Currently the only OS supported is Linux.

Usage:
        ./dl_wheels.py <dir_to_download_wheels>


The downloaded wheels can then be installed locally using:
        pip install --no-index --find-links <dir_of_downloaded_wheels> ddtrace
"""
import itertools
import os
import subprocess
import sys

ddtrace_version = "1.7.3"
pythons = [
        ("2.7", "cp27"),
        ("3.7", "cp37"),
        ("3.8", "cp38"),
        ("3.9", "cp39"),
        ("3.10", "cp310"),
        ("3.11", "cp311"),
]
arches = [
        "aarch64",
        "x86_64",
        "i686",
]
platforms = [
        "musllinux_1_1",
        "manylinux2014",
        "linux_x86_64",
]

dl_dir = os.path.abspath(sys.argv[1])
print("saving wheels to %s" % dl_dir)

for (python, abi), arch, platform in itertools.product(pythons, arches, platforms):
    print("Downloading %s %s %s wheel" % (python, arch, platform))
    # pip download ddtrace --no-deps --platform={arm64,amd64} --python-version={3.7,3.8,3.9,3.10,3.11} --dest <dir>
    cmd = [
        sys.executable, "-m", "pip", "download", "ddtrace==%s" % ddtrace_version,
        "--platform", "%s_%s" % (platform, arch),
        "--python-version", python,
        "--abi", abi,
        "--only-binary=:all:",
        "--dest", dl_dir,
    ]
    print(" ".join(cmd))
    subprocess.run(cmd, capture_output=True)
