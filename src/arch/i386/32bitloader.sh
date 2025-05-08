#!/bin/bash

# This script is used to generate the 32bit loader for the Datadog APM inject library.
# It creates the necessary symlinks and updates the /etc/ld.so.preload file to include the new library.
# It also handles the case where the library is already present in the preload file and replaces it with the new path.

# This script is intended to be run as root or with sudo privileges.
# It is recommended to run this script in a clean environment to avoid any conflicts with existing libraries.


# PAYLOAD_START
PAYLOAD="H4sIAAAAAAAAA+3aPU7DMBQH8Jc2QAUDLEgsiCxITMYtSdoLwMTEBcC0gURKGpSPoRNX4RA9Qo/RlY0VRkpcOxBVoQKpKgz/X/Xkr9dXu6sdinzY972EPSReGIsBC856LktjWiFe6DqOal133vKOrVre4U6XU9vh3LVdm9vFfNt22g5ZfJWb+E6eZiKxLAqDSCzLGwQijPNsHVtap8fzywvDMD7HzeJTjuwielbZt8ikE2rRFhmLRfZUmLov15+OvuKGVGzq9caSdVnj6jkb1K3LNaMSpbo5AAAAAAAAAAAAAAAAAACA/0TeeY+LeH2fxZOi3SjihdRd+bSIbVL33jukruF/jaV+miWZuCV2P8yZL1Kf2GA0TEeRarOEmOdf3yUi8uYzIgr6Py6/q/fc0OcY6302K+cz9f7fZrNY5k10HNTk7evchj7/VNcr3waYenyovyvzXnQsvhmQjnVf5pXvGKpM3Z6S+s9lzeq7BLOS19K1mtUCFlGv5ncBAP7aB/o0w48AKAAA"
# PAYLOAD_END

symlinks_32=(
    "lib/i386-linux-gnu" # debian (ubuntu)
    "lib"                # fedora (centos/rhel)
    "lib32"
)

symlinks_64=(
    "lib/x86_64-linux-gnu" # debian (ubuntu)
    "lib64"                # fedora (centos/rhel)
)

DATADOG_APM_INJECT_DIR="/opt/datadog-packages/datadog-apm-inject/stable/inject"
LIB_NAME="launcher.preload.so"
LIB_I386_NAME="launcher.preload.i386.so"
NEW_LD_PRELOAD_PATH="$DATADOG_APM_INJECT_DIR/\$LIB/$LIB_NAME"

if [ "$EUID" -ne 0 ]; then
    echo "This script must be run as root or with sudo privileges."
    exit 1
fi

# Parse arguments
DEBUG=""
FORCE=""
REVERT=""
while [[ $# -gt 0 ]]; do
    case "$1" in
        -d|--debug)
            DEBUG="debug"
            shift
            ;;
        -f|--force)
            FORCE="force"
            shift
            ;;
        -r|--revert)
            REVERT="revert"
            shift
            ;;
        -h|--help)
            echo "Usage: $0 [options]"
            echo "Options:"
            echo "  -d, --debug      Enable debug mode"
            echo "  -f, --force      Force overwrite existing symlinks"
            echo "  -h, --help       Show this help message"
            exit 0
            ;;
        *)
            shift
            ;;
    esac
done

if [ "$DEBUG" == "debug" ]; then
    set -x
fi

if [ "$FORCE" == "force" ]; then
    echo "Force mode enabled. Existing symlinks will be replaced."
else
    # treat all errors as fatal
    set -e
fi

if [ "$REVERT" == "revert" ]; then

    echo "Reverting /etc/ld.so.preload entry..."
    if grep -Fxq "$NEW_LD_PRELOAD_PATH" /etc/ld.so.preload; then
        LD_PRELOAD="" sed -i.bak "s|^$NEW_LD_PRELOAD_PATH\$|$DATADOG_APM_INJECT_DIR/$LIB_NAME|" /etc/ld.so.preload
        echo "Symlinks reverted and /etc/ld.so.preload entry removed."

    else
        echo "No entry found in /etc/ld.so.preload for $NEW_LD_PRELOAD_PATH"
    fi

    echo "Removing existing symlinks..."
    for dir in "${symlinks_32[@]}" "${symlinks_64[@]}"; do
        rm -f "$DATADOG_APM_INJECT_DIR/$dir/$LIB_NAME"
    done
    exit 0
fi

# iterate over the symlinks directories and create them
for dir in "${symlinks_32[@]}" "${symlinks_64[@]}"; do
    mkdir -p "$DATADOG_APM_INJECT_DIR/$dir"
done

# extract 32bit no-op payload
echo "$PAYLOAD" | base64 -d | tar -xz -C "$DATADOG_APM_INJECT_DIR"

# verify the payload extraction
if [ ! -f "$DATADOG_APM_INJECT_DIR/$LIB_I386_NAME" ]; then
    echo "Error: Failed to extract the payload."
    exit 1
fi

# generate 32bit(i386) symlinks
for dir in "${symlinks_32[@]}"; do
    ln -s "$DATADOG_APM_INJECT_DIR/$LIB_I386_NAME" "$DATADOG_APM_INJECT_DIR/$dir/$LIB_NAME"
done

# generate 64bit(x86_64) symlinks
for dir in "${symlinks_64[@]}"; do
    ln -s "$DATADOG_APM_INJECT_DIR/$LIB_NAME" "$DATADOG_APM_INJECT_DIR/$dir/$LIB_NAME"
done

# validate the symlinks
for dir in "${symlinks_32[@]}" "${symlinks_64[@]}"; do
    if [ ! -L "$DATADOG_APM_INJECT_DIR/$dir/$LIB_NAME" ]; then
        echo "Error: Symlink $DATADOG_APM_INJECT_DIR/$dir/$LIB_NAME not created."
        exit 1
    fi
done


if grep -Fxq "$NEW_LD_PRELOAD_PATH" /etc/ld.so.preload; then
    # Already present, do nothing
    :
elif grep -Fxq "$DATADOG_APM_INJECT_DIR/$LIB_NAME" /etc/ld.so.preload; then
    # Replace the old path with the new one
    sed -i.bak "s|^$DATADOG_APM_INJECT_DIR/$LIB_NAME\$|$NEW_LD_PRELOAD_PATH|" /etc/ld.so.preload
elif [ "$FORCE" = "force" ]; then
    # FORCE is set, add the new path
    echo "$NEW_LD_PRELOAD_PATH" >> /etc/ld.so.preload
fi
