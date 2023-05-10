#!/bin/bash

source common_build_functions.sh

if [ -z "${INJECT_VERSION}" ]; then
  if echo "$CI_COMMIT_TAG" | grep -E "^inject-" ; then
    INJECT_VERSION="${CI_COMMIT_TAG##*-}"
  else
    echo "INJECT_VERSION not available as an environment variable or as a commit tag"
    exit 1
  fi
fi

echo -n "$INJECT_VERSION" > auto_inject.version

mkdir generated

# Replace variables in templates
templates=( after_install.sh before_remove.sh ld.so.preload daemon.json dd-container-install dd-host-container-install dd-host-install dd-cleanup dd-install-ld-preload dd-install-docker-shim )

for template in "${templates[@]}"
do
  sed -e "s|BINARY_INSTALL_PATH_PLACEHOLDER|$BINARY_INSTALL_PATH|g" $template.template | \
  sed -e "s|DOGSTATSD_SOCKET_PATH_PLACEHOLDER|$DOGSTATSD_SOCKET_PATH|g" | \
  sed -e "s|UNIX_DOMAIN_SOCKET_PATH_DIR_PLACEHOLDER|$UNIX_DOMAIN_SOCKET_PATH_DIR|g" | \
  sed -e "s|UNIX_DOMAIN_SOCKET_PATH_PLACEHOLDER|$UNIX_DOMAIN_SOCKET_PATH|g" > generated/$template

  chmod +x generated/$template
done

# Build packages
fpm_wrapper datadog-apm-inject $INJECT_VERSION \
  --input-type dir \
  --before-remove generated/before_remove.sh \
  --before-install before_install.sh \
  --before-upgrade before_upgrade.sh \
  --after-install beta_message.sh \
  --config-files "/etc/datadog-agent/inject/docker_config.yaml" \
  ../preload_go/launcher.preload.so="$BINARY_INSTALL_PATH/launcher.preload.so" \
  ../preload_go/process="$BINARY_INSTALL_PATH/process" \
  ../preload_go/auto_inject_runc="$BINARY_INSTALL_PATH/auto_inject_runc" \
  generated/daemon.json="$BINARY_INSTALL_PATH/daemon.json" \
  generated/ld.so.preload="$BINARY_INSTALL_PATH/ld.so.preload" \
  common_functions.sh="$BINARY_INSTALL_PATH/common_functions.sh" \
  generated/dd-install-ld-preload="/usr/bin/dd-install-ld-preload" \
  generated/dd-install-docker-shim="/usr/bin/dd-install-docker-shim" \
  generated/dd-container-install="/usr/bin/dd-container-install" \
  generated/dd-host-container-install="/usr/bin/dd-host-container-install" \
  generated/dd-host-install="/usr/bin/dd-host-install" \
  generated/dd-cleanup="/usr/bin/dd-cleanup" \
  docker_config.yaml="/etc/datadog-agent/inject/docker_config.yaml"
