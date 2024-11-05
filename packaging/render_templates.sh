#!/bin/bash

mkdir -p generated
sed -e "s|BINARY_INSTALL_PATH_PLACEHOLDER|$BINARY_INSTALL_PATH|g" "ld.so.preload.template" > "generated/ld.so.preload"
chmod +x "generated/ld.so.preload"
