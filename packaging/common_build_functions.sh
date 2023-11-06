#!/bin/bash

set -xe

source common_functions.sh

function fpm_wrapper() {
  output_name=$1
  output_version=$2


  case "$PACKAGE_TYPE" in
      "deb-x64")
          output_type="deb"
          output_package="${output_name}_${output_version}-1_amd64.deb"
          output_arch="amd64"
          ;;
       "rpm-x64")
          output_type="rpm"
          output_package="${output_name}-${output_version}-1.x86_64.rpm"
          output_arch="x86_64"
          ;;
       "deb-arm64")
          output_type="deb"
          output_package="${output_name}_${output_version}-1_arm64.deb"
          output_arch="arm64"
          ;;
       "rpm-arm64")
          output_type="rpm"
          output_package="${output_name}-${output_version}-1.aarch64.rpm"
          output_arch="aarch64"
          ;;
   esac

  fpm --name "$output_name" \
    --package "$output_package" \
    --output-type "$output_type" \
    --version "$output_version" \
    --architecture "$output_arch" \
    --iteration 1 \
    --maintainer "Datadog Packages <package@datadoghq.com>" \
    --vendor "Datadog <package@datadoghq.com>" \
    --verbose \
    --deb-recommends "datadog-signing-keys >= 1.3.1" \
    --rpm-rpmbuild-define  "_build_id_links none" \
    "${@:3}"

  if [ -n "$SKIP_SIGNING" ] ; then
    exit 0
  fi

  set +x
  if [ "$PACKAGE_TYPE" = "deb-x64" ] || [ "$PACKAGE_TYPE" = "deb-arm64" ] ; then
    # Sign deb package

    # The debsigs package can't be used directly because the GPG keys require a passphase
    # This roughly follows: https://gitlab.com/gitlab-org/omnibus/-/blob/8.2.1-stable/lib/omnibus/packagers/deb.rb#L438
    mkdir -p deb-sign
    cd deb-sign

    # Extract package
    ar x "../$output_package"

    # Concatenate contents together
    cat debian-binary control.tar.gz data.tar.gz > full-contents

    # Sign contents
    echo "$DEB_SIGNING_PASSPHRASE" | gpg --armor --sign --detach-sign --batch --no-tty \
      --pinentry-mode loopback \
      --passphrase-fd 0 \
      --default-key "$DEB_GPG_KEY_FINGERPRINT" \
      -o _gpgorigin \
      full-contents

    # Add signature back to original package
    ar rc "../$output_package" _gpgorigin

    cd ..
    rm -rf deb-sign
  else
    # Sign rpm package
    RPM_MACROS="
%_signature gpg
%_gpg_name $RPM_GPG_KEY_NAME
%_gpg_path $HOME/.gnupg

%__gpg_sign_cmd %{__gpg} \
    gpg --yes --no-tty --no-verbose --no-armor --batch \
    --pinentry-mode loopback --digest-algo sha256 --no-secmem-warning \
    --passphrase-file .rpmpassphrase \
    -u \"%{_gpg_name}\" -sbo %{__signature_filename} \
    %{__plaintext_filename}"

    echo "$RPM_MACROS" > ~/.rpmmacros
    rpm --addsign "$output_package"
  fi
  set -x
}

function get_current_package_version() {
  local package_name=$1
  local __resultvar=$2

  apt update
  local current_version
  current_version=$(apt-cache policy "$package_name" | grep --only-matching -P "Candidate: \K[0-9\.]*" || echo 0)

  if [ "$current_version" = 0 ]; then
    echo "WARNING: Unable to determine current version. Using 0"
  fi

  eval $__resultvar="'$current_version'"
}

