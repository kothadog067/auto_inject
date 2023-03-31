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

  if [[ $PACKAGE_TYPE = deb* ]] ; then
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
    gpg --force-v3-sigs --yes --no-tty --no-verbose --no-armor --batch \
    --pinentry-mode loopback --digest-algo sha256 --no-secmem-warning \
    --passphrase-file .rpmpassphrase \
    -u \"%{_gpg_name}\" -sbo %{__signature_filename} \
    %{__plaintext_filename}"

    echo "$RPM_MACROS" > ~/.rpmmacros
    rpm --addsign "$output_package"
  fi
}

function get_current_package_version() {
  local package_name=$1
  local __resultvar=$2

  apt update
  local current_version=$(apt-cache policy $package_name | grep --only-matching -P "Candidate: \K[0-9\.]*")

  if [ -z "$current_version" ]; then
    echo "WARNING: Unable to determine current version. Using 0"
    current_version=0
  fi

  eval $__resultvar="'$current_version'"
}

# Returns the next minor version of a package, removing any patch versions in the provided variable
function get_next_package_version() {
  local package_name=$1
  local __resultvar=$2

  get_current_package_version $package_name internal_current_version

  # Inspired by https://stackoverflow.com/questions/8653126/how-to-increment-version-number-in-a-shell-script/64390598#64390598
  local array=($(echo "$internal_current_version" | tr . '\n'))
  array[1]=$((array[1]+1))
  next_version=$(IFS=. ; echo "${array[*]:0:2}")

  eval $__resultvar="'$next_version'"
}