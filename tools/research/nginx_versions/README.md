# Container Image Scanning Framework

A Make-based framework for extracting and scanning files from container images across multiple platforms.

## Quick Start

```bash
# Scan all tags in interesting_versions.txt
make -j 10

# Output: build/all_scanned.csv
```

## Configuration

Create a project-specific Makefile that sets required variables and includes `Makefile.common`:

```makefile
# Makefile.nginx - Example configuration

# Required: Script to extract files from images
FILE_EXTRACTOR := ./nginx_interesting_file_extractor.sh

# Required: Scanner name:script pairs (space-separated for multiple)
FILE_SCANNERS := nginx_version:./nginx_file_scanner.sh

include Makefile.common
```

### Configuration Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `FILE_EXTRACTOR` | (required) | Script that extracts files from an image |
| `FILE_SCANNERS` | (required) | Space-separated `name:script` pairs |
| `TAGS_FILE` | `interesting_versions.txt` | File containing image tags (one per line) |
| `SUPPORTED_PLATFORMS` | `linux/amd64 linux/arm64` | Platforms to extract and scan |

### File Extractor Contract

The `FILE_EXTRACTOR` script receives:
- `$1` - Image digest tag (e.g., `docker.io/library/nginx@sha256:abc123...`)
- `$2` - Temporary directory to extract files into

Must output: Space-separated list of extracted file paths (relative to temp dir)

### File Scanner Contract

Scanner scripts receive:
- `$1` - Path to extracted file contents
- `$2+` - Original paths of the file in the image

Environment:
- `DEP_ELF_SCANNER_TOOL` - Path to the ELF scanner binary (if needed)

Must output: Lines to be included in scan results (CSV format recommended)

## Build Targets

| Target | Description |
|--------|-------------|
| `make` / `make all` | Build `all_scanned.csv` with results from all tags |
| `make clean` | Remove all build artifacts |
| `make list` | List all tags from the tags file |
| `make tags_extracted` | Extract files from all tags (without scanning) |
| `make tags_scanned` | Scan all tags (builds `tag_scanned` for each) |

### Per-Tag Targets

```bash
# Resolve digest for a specific tag
make build/docker.io__library__nginx_1.24.0/digest

# Extract files for a tag
make build/docker.io__library__nginx_1.24.0/tag_extracted

# Scan a tag
make build/docker.io__library__nginx_1.24.0/tag_scanned
```

## Directory Structure

```
build/
├── all_scanned.csv                    # Final aggregated results
└── docker.io__library__nginx_1.24.0/  # Tag directory (slashes→__, colon→_)
    ├── tag                            # Contains: docker.io/library/nginx:1.24.0
    ├── tag_scanned                    # Aggregated scan results for this tag
    └── _digest_sha256_abc123.../      # Digest directory
        ├── digest                     # Contains: sha256:abc123...
        ├── digest_tag                 # Contains: docker.io/library/nginx@sha256:abc123...
        ├── platforms                  # Contains: linux/amd64\nlinux/arm64
        ├── digest_scanned             # Aggregated results for this digest
        └── platform_linux_amd64/      # Platform directory
            ├── platform_digest_tag    # Platform-specific digest tag
            ├── platform               # Contains: linux/amd64
            ├── tag                    # Contains: docker.io/library/nginx:1.24.0
            ├── platform_extracted     # Marker: extraction complete
            ├── platform_scanned       # Aggregated scanner results
            ├── scanned_<scanner>      # Results from specific scanner
            └── file_<sha1>/           # Extracted file (by content hash)
                ├── contents           # The actual file
                ├── paths              # Original paths in image
                └── <scanner>_results.txt
```

## Output Format

The `all_scanned.csv` output uses semicolon-separated values:

```
tag;digest;platform;scanner;file_sha1;paths;scanner_output...
```

Example:
```
docker.io/library/nginx:1.24.0;sha256_abc123;linux/amd64;nginx_version;5647bfa...;/usr/sbin/nginx;.rodata;0x194;404;'nginx/1.24.0'
```

## Scripts

| Script | Purpose |
|--------|---------|
| `scripts/populate-digest-data.sh` | Resolves tag to digest, creates platform directories |
| `scripts/populate-platform-data.sh` | Extracts files from a platform image |
| `scripts/run-scanner.sh` | Runs a scanner on all extracted files |
| `scripts/prepend-lines.sh` | Helper to prepend prefixes to CSV lines |

## Dependencies

- `crane` - Container registry tool for fetching images
- `jq` - JSON processor (for manifest parsing)
- `docker` - For building the ELF scanner tool

## Parallel Execution

The framework supports parallel execution:

```bash
make -j 10  # Run up to 10 jobs in parallel
```

Make's dependency graph ensures proper ordering while maximizing parallelism.
