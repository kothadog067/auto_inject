#!/bin/bash

versions=($(gh release ls --json "name" --template '{{range .}}{{.name}}{{"\n"}}{{end}}' | grep -E '^(v|0)' | tac))
target="DataDog/dd-auto-inject"
for version in "${versions[@]}"; do
  # Fetch release notes for the version
  release_notes=$(gh release view "$version" --json body --template '{{.body}}' | sed -E 's|(in )?https://github\.com/DataDog/auto_inject[^ ]*||g')

  echo "Found version: $version"
  
  # Check if the release already exists in the target repository
  if ! gh release view "$version" --repo "$target" &>/dev/null; then
    # Create a new release in the target repository
    echo "$release_notes" | gh release create "$version" --repo "$target" --notes-file -
    echo "Publishing to $target"
  else
    # Update release notes if they differ
    existing_notes=$(gh release view "$version" --repo "$target" --json body --template '{{.body}}')
    if [[ "$release_notes" != "$existing_notes" ]]; then
      echo "$release_notes" | gh release edit "$version" --repo "$target" --notes-file -
      echo "Publishing an UPDATE to $target"
    else
        echo "Release notes for $version already exists in $target and there is nothing to update, skipping."
    fi
  fi
  echo ""
done
