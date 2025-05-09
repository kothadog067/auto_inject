#!/bin/bash

PATH_TO_TARGET="$1"
YAML_PATH="/etc/datadog-agent/inject/policies.yaml"

# Default values
MATCH_TYPE="prefix"

print_help() {
    echo "Usage: $0 [-h|--help] [-m|--match <e|exact|p|prefix>] <path_to_target>"
    echo ""
    echo "  +--------------------------------------------------------------------------------------+"
    echo "  | NOTE: Ensure that the <path_to_target> is provided exactly as you would invoke it.   |"
    echo "  | For instance, if you run 'foo.sh' using './foo.sh', make sure <path_to_target> is    |"
    echo "  | './foo.sh' and that it is accessible from your current working directory.            |"
    echo "  +--------------------------------------------------------------------------------------+"
    echo ""
    echo "  -h, --help         Show this help message"
    echo "  -m, --match        Specify match type (e|exact or p|prefix) default is '$MATCH_TYPE'"
}

# Argument parsing
while [[ $# -gt 0 ]]; do
    case "$1" in
        -h|--help)
            print_help
            exit 0
            ;;
        -m|--match)
            case "$2" in
            e|exact)
                MATCH_TYPE="exact"
                ;;
            p|prefix)
                MATCH_TYPE="prefix"
                ;;
            *)
                echo "Error: Invalid value for -m|--match. Use 'e' or 'exact' for exact match, and 'p' or 'prefix' for prefix match."
                print_help
                exit 1
                ;;
            esac
            shift 2
            ;;
        *)
            PATH_TO_TARGET=$(realpath "$1")
            shift
            ;;
    esac
done

if [ -z "$PATH_TO_TARGET" ] || [ ! -f "$PATH_TO_TARGET" ] ; then
    echo "Error: <path_to_target> is required, and needs to be a valid path to a file."
    echo -e "Please provide a path to a valid file.\n"
    print_help
    exit 1
fi

YAML_TEMPLATE=$(cat <<EOF

deny:
  - match: _match_
    command_line: cmds
EOF
)

YAML_HEAD=$(cat <<EOF
version: 1
instrument_default_supported_processes: true

EOF
)

RESULT=""

# if shebang or not
SHEBANG_PATH=$(head -n 1 "$PATH_TO_TARGET" | sed -n 's/^#!\(.*\)/\1/p')

# check file exist:
if [ -f "$YAML_PATH" ]; then
    FILE_SIZE=$(stat -c "%s" $YAML_PATH)
    if [ $FILE_SIZE -eq 0 ]; then
        RESULT+="$YAML_HEAD"
    fi
else
    echo "[i] File $YAML_PATH does not exist."
    echo "[i] Please create the file: $YAML_PATH"
    
    RESULT+="$YAML_HEAD"
fi

YAML_TEMPLATE="${YAML_TEMPLATE/"_match_"/$MATCH_TYPE}"

if [ -z "$SHEBANG_PATH" ]; then
    echo "[i] No shebang found in $PATH_TO_TARGET"
    RESULT+="${YAML_TEMPLATE/"cmds"/$PATH_TO_TARGET}"
else
    echo "[i] #! found: $SHEBANG_PATH"
    CMD_ARRAY="[\"${SHEBANG_PATH}\", \"${PATH_TO_TARGET}\"]"
    RESULT+="${YAML_TEMPLATE/"cmds"/$CMD_ARRAY}"
fi

echo -e "\n[i] Add the following lines to $YAML_PATH:"
echo "$RESULT"

echo -e "\n\n[i] Once you're done execute: \n\nsudo /opt/datadog-packages/datadog-apm-inject/stable/inject/process apply-config \n"



# version: 1
# instrument_default_supported_processes: true
# deny:
#   - match: exact
#     command_line: ["/usr/bin/python3", "/opt/devenv/bin/az"]





