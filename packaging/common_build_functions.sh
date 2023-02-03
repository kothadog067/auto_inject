#!/bin/bash

set -xe

source common_functions.sh

function fpm_wrapper() {
  output_name=$1
  output_version=$2

  if [[ $PACKAGE_TYPE = deb* ]] ; then
      output_type="deb"
      output_package="${output_name}_${output_version}-1_amd64.deb"
  else
      output_type="rpm"
      output_package="${output_name}-${output_version}-1.x86_64.rpm"
  fi

  fpm --name "$output_name" \
    --package "$output_package" \
    --output-type "$output_type" \
    --version "$output_version" \
    --iteration 1 \
    --maintainer "Datadog Packages <package@datadoghq.com>" \
    --vendor "Datadog <package@datadoghq.com>" \
    --verbose \
    --deb-recommends "datadog-signing-keys >= 1.2.0" \
    --rpm-rpmbuild-define  "_build_id_links none" \
    "${@:3}"
}