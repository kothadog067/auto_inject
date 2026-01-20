# Nginx Version Detection from LD_PRELOAD

Research on detecting nginx version from within an LD_PRELOAD shared library without spawning processes or accessing external files. (modeled after ../../lang/jvm/VERSION.md)

## Problem

LD_PRELOAD libraries need nginx version before nginx fully initializes. Traditional methods don't work:
- Can't spawn `nginx -v` (slow, may fail in containers, requires fork)
- Hard-coded tables break with unknown release, and private recompilation
- there is no exported symbol which has the version information - its passed around as #define macro

## Solution

Scan .rodata for "nginx/" signature followed by version string.

## Why version is placed there
Nginx embeds version strings in the format "nginx/X.Y.Z" in its rodata section. These strings are used by nginx's help and version display functions (`show_version`, `show_help`).

The version string appears in help text like:
```
nginx version: nginx/1.25.3
```

**Detection strategy:**
1. Iterate through all loaded PT_LOAD segments with read permission
2. Search first 1200 bytes for "nginx/" signature (limited to avoid ASAN issues)
3. Extract and parse semantic version (X.Y.Z) immediately after signature
4. Skip invalid version candidates and continue searching until valid version found

## Test Results

In https://github.com/DataDog/auto_inject_db/blob/main/research/nginx_official_versions we store the list of all tested images. Including tracking the actual image digests that were scanned, to avoid case where an unexpected update to the image was missed.


The aggregated results show that the data exists within first 1200 bytes of the .rodata section
https://github.com/DataDog/auto_inject_db/blob/main/research/nginx_official_versions/generated_result_max_data_location.txt
