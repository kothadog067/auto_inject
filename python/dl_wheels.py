#!/usr/bin/env python3
"""
Script to download all required wheels (including dependencies) of the ddtrace
Python package for relevant Python versions (+ abis), C library platforms and
architectures.

Currently the only OS supported is Linux.

Usage:
        ./dl_wheels.py --help


The downloaded wheels can then be installed locally using:
        pip install --no-index --find-links <dir_of_downloaded_wheels> ddtrace
"""
import argparse
import itertools
import os
import subprocess
import sys


supported_pythons = ["2.7", "3.6", "3.7", "3.8", "3.9", "3.10", "3.11"]
supported_arches = ["aarch64", "x86_64", "i686"]
supported_platforms = ["musllinux_1_1", "manylinux2014"]

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument(
        "--python-version",
        choices=supported_pythons,
        action="append",
        required=True,
)
parser.add_argument(
        "--arch",
        choices=supported_arches,
        action="append",
        required=True,
)
parser.add_argument(
        "--platform",
        choices=supported_platforms,
        action="append",
        required=True,
)
parser.add_argument("--ddtrace-version", type=str, required=True)
parser.add_argument("--output-dir", type=str, required=True)
parser.add_argument("--dry-run", action="store_true")
parser.add_argument("--verbose", action="store_true")
args = parser.parse_args()

dl_dir = args.output_dir
print("saving wheels to %s" % dl_dir)

for python_version, arch, platform in itertools.product(args.python_version, args.arch, args.platform):
    print("Downloading %s %s %s wheel" % (python_version, arch, platform))
    abi = "cp%s" % python_version.replace(".", "")
    if python_version in ["2.7", "3.5", "3.6", "3.7"]:
        abi += "m"
    cmd = [
        sys.executable, "-m", "pip", "download", "ddtrace==%s" % args.ddtrace_version,
        "--platform", "%s_%s" % (platform, arch),
        "--python-version", python_version,
        "--abi", abi,
        "--only-binary=:all:",
        "--dest", dl_dir,
    ]
    if args.verbose:
        print(" ".join(cmd))

    if not args.dry_run:
        subprocess.run(cmd, capture_output=not args.verbose, check=True)
        wheel_files = [f for f in os.listdir(dl_dir) if f.endswith(".whl")]
        for whl in wheel_files:
            subprocess.run(["unzip", "-o", os.path.join(dl_dir, whl), "-d", dl_dir])
