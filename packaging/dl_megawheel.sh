#!/bin/bash

python3 -m pip install -U pip>=22.0
python3 -m pip install packaging
mkdir -p wheels
./dl_wheels.py \
        --python-version=3.11 \
        --python-version=3.10 \
        --python-version=3.9 \
        --python-version=3.8 \
        --python-version=3.7 \
        --ddtrace-version=$DDTRACE_VERSION \
        --arch x86_64 \
        --arch aarch64 \
        --platform musllinux_1_1 \
        --platform manylinux2014 \
        --output-dir $OUTPUT_DIR \
        --verbose
