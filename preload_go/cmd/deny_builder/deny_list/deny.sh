#!/bin/sh

# Create files for storing executable list and Python scripts
executables_tmp=$(mktemp)
python_scripts_tmp=$(mktemp)
echo "Writing files to $executables_tmp and $python_scripts_tmp"

# Split the PATH variable by ':' and iterate over each directory
IFS=:
for dir in $PATH; do
  echo "Checking... $dir"

  # Skip if the path is empty or doesn't exist
  if [ -z "$dir" ] || [ ! -d "$dir" ]; then
    continue
  fi

  # Skip files where the filename contains 'python' (case-insensitive)
  if echo "$dir" | grep -iq '/mnt/c'; then
    continue
  fi

  # Find all files recursively in the current directory
  find "$dir" -type f 2>/dev/null | while IFS= read -r file; do
    # Get the base name of the file (just the filename, without directories)
    filename=$(basename "$file")

    # Skip files where the filename contains 'python' (case-insensitive)
    if echo "$filename" | grep -iq 'python'; then
      echo "Skipping python: $filename"

      continue
    fi

    # Check if the file is executable by anyone (user, group, others)
    if [ -r "$file" -a -x "$file" ]; then
      # Add to the list of executables (write to the temp file)
      echo "$file" >> "$executables_tmp"
    fi

    # Check if the file contains a shebang line with 'python' (case-insensitive)
    # head -n 1 gets the first line, and grep -iq checks for a case-insensitive match of 'python' in it
    if head -n 1 "$file" | grep -iq '#!.*python'; then
      # Add to the list of Python scripts (write to the temp file)
      echo "$file" >> "$python_scripts_tmp"
    fi
  done
done

# Extract the distributor and release from /etc/lsb-release
if [ -f /etc/lsb-release ]; then
  distributor=$(awk -F= '/^DISTRIB_ID=/{print tolower($2)}' /etc/lsb-release | tr -s ' .' '_' )
  release=$(awk -F= '/^DISTRIB_RELEASE=/{print $2}' /etc/lsb-release | tr -s ' .' '_' )
else
  distributor=$(awk -F= '/^NAME=/ {sub(/"/, "", $2); sub(/"$/, "", $2); print tolower($2)}' /etc/os-release | tr -s ' .' '_' )
  release=$(awk -F= '/^VERSION_ID=/ {sub(/"/, "", $2); sub(/"$/, "", $2); print tolower($2)}' /etc/os-release | tr -s ' .' '_' )
fi

distib="${distributor}_${release}"

# write the files to the output directory
outputDir="$HOME/"

# Filter out any empty lines and sort
sed '/^$/d' "$executables_tmp" | sort -fVu > "${outputDir}deny_${distib}.txt"
sed '/^$/d' "$python_scripts_tmp" | sort -fVu > "${outputDir}python_${distib}.txt"

# Clean up the temporary files
rm -f "$executables_tmp" "$python_scripts_tmp"
