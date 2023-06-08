#!/bin/bash

source common_build_functions.sh

mkdir -p generated

# Replace variables in templates
templates=( after_install.sh before_remove.sh ld.so.preload daemon.json dd-container-install dd-host-container-install dd-host-install dd-cleanup )

for template in "${templates[@]}"
do
  sed -e "s|BINARY_INSTALL_PATH_PLACEHOLDER|$BINARY_INSTALL_PATH|g" "$template.template" | \
  sed -e "s|DOGSTATSD_SOCKET_PATH_PLACEHOLDER|$DOGSTATSD_SOCKET_PATH|g" | \
  sed -e "s|UNIX_DOMAIN_SOCKET_PATH_DIR_PLACEHOLDER|$UNIX_DOMAIN_SOCKET_PATH_DIR|g" | \
  sed -e "s|UNIX_DOMAIN_SOCKET_PATH_PLACEHOLDER|$UNIX_DOMAIN_SOCKET_PATH|g" > "generated/$template"

  chmod +x "generated/$template"
done