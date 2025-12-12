# JVM Version Detection from LD_PRELOAD

Research on detecting JVM version from within an LD_PRELOAD shared library without JNI or spawning processes.

## Problem

LD_PRELOAD libraries need JVM version before JVM initializes. Traditional methods don't work:
- JNI not available yet
- Can't spawn `java -version` (slow, may fail in containers)
- Hard-coded tables break

## Solution

Scan last 100 bytes of `.rodata` ELF section for version string.

**Why .rodata over release file:**
- Faster: direct memory access, no syscalls or text parsing
- Safer: file I/O can be hooked by other LD_PRELOAD libraries
- More reliable: `.rodata` can't be deleted or have permissions changed

## Key Finding

Version strings consistently within 13-45 bytes of `.rodata` section end:
- AMD64: 13-25 bytes (median: 14 bytes)
- ARM64: 28-45 bytes (median: 40 bytes)

**100% detection success rate** across 74 working JVM configurations.

## Test Results

Tested 78 configurations (39 images × 2 architectures):
- **Passed:** 74/78 (95%)
- **Failed:** 4/78 (missing Docker images only)

All failures due to unavailable images, not detection failures.

### Tested Vendors

| Vendor | Versions | Success |
|--------|----------|---------|
| Eclipse Temurin | 8, 11, 17, 21, 25 | 10/10 |
| Amazon Corretto | 8, 11, 17, 21, 25 | 10/10 |
| Azul Zulu | 8, 11, 17, 21, 25 | 10/10 |
| BellSoft Liberica | 8, 11, 17, 21, 25 | 10/10 |
| Microsoft OpenJDK | 11, 17, 21, 25 | 8/8 |
| GraalVM Community | 21, 25 | 4/4 |
| IBM Semeru (OpenJ9) | 8, 11, 17, 21 | 8/8 |
| Azul Prime (Zing) | 8, 11, 17, 21 | 8/8 |
| SAP Machine | 11, 17, 21 | 5/6 |
| IBM Java (legacy) | 8, latest | 2/4 |

## Version Formats

Modern (JDK 9+): `21.0.9+10-LTS`, `17.0.14+8-LTS`, `21.0.3+8-jvmci-23.1-b33`  
Legacy (JDK 8): `1.8.0_432-b06`

## Usage

```bash
# Run all tests (~2-10 min with cached images)
./test_jvm_version.sh

# Custom config
MAX_WORKERS=8 OUT_DIR="my-results" ./test_jvm_version.sh

# View results
grep "Version:" results/*.txt
grep -l "SUCCESS" results/*.txt | wc -l
```

## Implementation

```c
char* detect_jvm_version() {
    elf_section_t rodata = find_elf_section(".rodata");
    buffer = read_last_bytes(rodata, 100);
    return find_version_pattern(buffer);
}
```

Pattern: `[0-9]{1,2}(\.[0-9]+){1,3}[+\-].*` for modern, `1\.[0-9]\.[0-9]_[0-9]+.*` for legacy.

## Test Output

Each test produces:
- Release file contents (if exists)
- `.rodata` section location and size
- Version strings found in last 100 bytes with distances
- `java -version` output for verification

SUCCESS marker indicates detection worked.

## Troubleshooting

**Script hangs:**
```bash
docker ps -q | xargs docker kill  # Kill hung containers
# Then Ctrl+C and check results/ directory
```

**Reduce load:**
```bash
MAX_WORKERS=4 ./test_jvm_version.sh
```

**Skip problematic images:**
Edit `IMAGES` array in script, comment out problem lines.

## Requirements

- Docker
- bash
- ~8GB disk for images

## References

- JEP 322: Time-Based Release Versioning
- OpenJDK release file format
- ELF `.rodata` section structure
