# AGENTS.md - Datadog Auto-Inject

Comprehensive reference for AI agents working on this codebase.

## Project Overview

**Datadog Auto-Inject** injects APM tracers into new processes at runtime. It uses `LD_PRELOAD` on Linux to intercept process startup, detect the language runtime, and inject the appropriate Datadog tracing library.

### Architecture

```
┌─────────────────────────────────────────────────────┐
│  Shared Library (C: src/libinject.c)                │
│  Loaded via LD_PRELOAD on every new process         │
│  Detects language, forks Go processor               │
└────────────────┬────────────────────────────────────┘
                 │
┌────────────────▼────────────────────────────────────┐
│  Go Processor (preload_go/cmd/process)              │
│  Applies policies, injects env vars per language    │
│  Sub-commands: inject, library_entrypoint,          │
│    apply-config, crash_receiver, version            │
└────────────────┬────────────────────────────────────┘
                 │
    ┌────────────┼────────────┬──────────┬────────────┐
    │ Java       │ Python     │ Node.js  │ Ruby/.NET/ │
    │ processor  │ processor  │ processor│ PHP        │
    └────────────┴────────────┴──────────┴────────────┘
```

### Key Directories

| Directory | Language | Purpose |
|-----------|----------|---------|
| `src/` | C (C23) | Shared library (`launcher.preload.so`) - process interception, language detection, env injection |
| `src/lang/` | C | Language-specific handlers (jvm, python, nodejs, ruby, dotnet, php) |
| `src/linux/` | C | Linux platform code (crash tracking, Go processor integration, nginx) |
| `src/windows/` | C | Windows DLL implementation (CMake-based) |
| `src/test/` | C | C unit tests (utest.h framework) |
| `preload_go/` | Go 1.25 | Go processor - policy application, injection logic |
| `preload_go/cmd/` | Go | CLI entry points (process, auto_inject_runc, telemetry_forwarder) |
| `preload_go/processor/` | Go | Language-specific injection processors |
| `preload_go/inject/` | Go | Core injection logic and configuration |
| `test/` | Python | Integration tests (pytest, Docker-based) |
| `packaging/` | Shell | OCI packaging |
| `releaser/` | Go | Release tooling |
| `tools/` | Mixed | Utilities (JSON-to-FlatBuffers converter, etc.) |

---

## Building

All build commands run inside a Docker container by default. The container is built automatically from `.gitlab/Dockerfile`.

### Quick Reference

```bash
make build              # Build everything (C + Go)
make build-c            # Build C shared library only
make build-go           # Build Go binaries only
make test               # Run all unit tests (C + Go)
make test-c             # Run C unit tests (with ASan/UBSan)
make test-go            # Run Go unit tests (with coverage)
make fmt                # Format all code (C + Go + Python)
make fmt-check          # Check formatting (CI uses this)
make integration_test   # Run Python integration tests
make clean              # Remove build artifacts
make shell              # Interactive shell inside build container
```

### Build Environment Variables

| Variable | Default | Purpose |
|----------|---------|---------|
| `INJECT_VERSION` | `"unknown"` | Version string baked into binaries |
| `INSTALL_PATH` | `/opt/datadog-packages/datadog-apm-inject/$(INJECT_VERSION)` | Runtime installation path |
| `PROCESS_PATH` | (none) | Override Go process binary path (development) |
| `STRIPPED` | (unset) | If set, strips symbols from Go binaries |
| `IN_DOCKER` | auto-detected | Skip Docker wrapping if already in container |

### C Build Details

- **Compiler:** gcc for production, clang for tests
- **Standard:** C23 (`-std=c23`)
- **Flags:** `-pedantic-errors -Werror -Wall -Wextra` (very strict)
- **Sanitizers:** ASan + UBSan enabled for tests
- **Dependencies:** libcurl, mjson, libpolicies (dd-policies-engine), PCRE2 (tests)
- **Output:** `src/launcher.preload.so`
- **Formatter:** clang-format (Chromium style, 100 col limit)

### Go Build Details

- **Version:** Go 1.25.5
- **CGO:** Disabled (`CGO_ENABLED=0`)
- **Module:** `github.com/datadog/preload_go`
- **Output:** `preload_go/bin/process`, `preload_go/bin/auto_inject_runc`, `preload_go/bin/telemetry_forwarder`
- **Formatter:** gofmt + goimports
- **Linter:** golangci-lint v2 + staticcheck

---

## Testing

### C Unit Tests

```bash
make test-c                              # Run all C tests
# Inside Docker container:
make -C src test                         # Direct invocation
make -C src test FILTER='version.*'      # Filter by test name
make -C src list-tests                   # List available tests
```

- Framework: `utest.h` (single-header, in `src/test/`)
- Tests compiled with clang + ASan + UBSan
- Memory leak detection enabled
- Test sources: `src/test/*.c`, `src/test/utils/*.c`, `src/test/mocks/*.c`

### Go Unit Tests

```bash
make test-go                             # Run all Go tests
# Inside Docker container:
go test ./... -cover                     # Direct invocation
go test ./processor/... -run TestIgnore  # Specific package/test
```

- Framework: `testing` + `github.com/stretchr/testify`
- Comparison: `github.com/google/go-cmp`
- Table-driven tests are the norm
- Test fixtures in `preload_go/processor/testdata/`

### Python Integration Tests

```bash
make integration_test                    # All integration tests
make integration_test ARGS="-k java"     # Filter by keyword
pytest -vvs -n auto test/ --ignore=test/windows  # Direct invocation
```

- Framework: pytest + pytest-xdist (parallel)
- Docker-based: tests build and run containers
- Test agent: `ddapm-test-agent` container for trace/telemetry validation
- Markers: `skip_on_arm64`, `container_smoke` (excluded by default)
- Requirements: `requirements.txt` (pytest, aiohttp, httpx, protobuf, ddapm-test-agent, ruff)

---

## Code Conventions

### C Conventions

**Naming:**
- Functions: `snake_case`, prefixed by module (`config_init`, `language_detected`, `wls_evaluate`)
- Types: `snake_case` with `_t` suffix for typedefs (`env_t`, `arena_t`, `semver_t`)
- Macros/Constants: `UPPER_CASE` (`DD_LOG_ERROR`, `LOG_SINK_STDERR`, `SDK_VERSION_MAX_LEN`)
- Static functions for internal use, public functions declared in headers

**Error Handling:**
- Custom `result` type: `.msg == NULL` means success
- Helper functions: `is_error()`, `is_ok()`, `error_msg()`, `error_from_errno()`
- Early return pattern for validation failures
- `goto` for cleanup in error paths

**Memory Management:**
- Arena allocator (`arena_t`) — no raw malloc/free
- `arena_alloc(arena, Type)`, `arena_calloc(arena, Type, N)`
- Fixed-size stack buffers for temporary strings
- `snprintf_safer()`, `strncpy_safer()` for string safety

**Logging:**
- `DD_LOG_ERROR(fmt, ...)`, `DD_LOG_WARNING(...)`, `DD_LOG_INFO(...)`, `DD_LOG_DEBUG(...)`
- Routes to stderr, stdout, or syslog depending on config

**Includes:**
- `#pragma once` for header guards
- Order: system headers → `<dd/...>` headers → local `"..."` headers
- `#define _GNU_SOURCE` before includes when needed

**Style:**
- clang-format with Chromium base style
- 100 character column limit
- Pointer alignment: right (`int *ptr`)
- Block indent for multi-line arguments

### Go Conventions

**Naming:**
- Packages: lowercase single word (`processor`, `inject`, `config`)
- Exported types: PascalCase (`Processor`, `InjectionConfig`)
- Private functions: camelCase
- Constants: PascalCase for exported, camelCase for private

**Error Handling:**
- Custom error types implement `error` interface with `Unwrap()` for chaining
- Standard `if err != nil` pattern
- `errors.Is()` for type checking
- Deferred cleanup ignores errors: `defer _ = f.Close()`

**Logging:**
- `go.uber.org/zap` structured logging
- Logger passed via config structs
- Fields: `zap.String(...)`, `zap.Error(...)`, `zap.Int(...)`

**Testing:**
- Table-driven tests with `t.Run()` subtests
- `testify` for assertions (`assert.Equal`, `require.NoError`)
- `go-cmp` for detailed diffs
- `t.TempDir()` for temporary test directories

**Patterns:**
- `Processor` interface for language-specific injection
- Lazy initialization with cached pointer fields
- Generic helpers: `ptr[T any](t T) *T`
- `strings.Cut()` for parsing
- Build tags: `//go:build linux`

### Python Test Conventions

**Test Organization:**
- One file per language/feature: `test_java.py`, `test_deny.py`, etc.
- `test_injector.py` is the primary integration test file
- Shared fixtures in `conftest.py` (session-scoped builds, function-scoped state)
- Helpers in `common.py`, `docker.py`, `fake_agent.py`

**Test Naming:** `test_<feature>_<scenario>` (e.g., `test_library_injected`, `test_deny_debian_bin`)

**Parametrization:**
- Heavy use of `@pytest.mark.parametrize` with custom `ids`
- Matrix testing across OS images, shells, languages
- Use `ids=lambda test: test["name"]` for readable test names

**Docker Integration:**
- `DockerImage` / `DockerContainer` wrappers in `docker.py`
- Multi-layer builds: injector binary → inject wrapper → language image
- Image names include MD5 hash of Dockerfile for caching
- pytest-xdist worker ID appended to prevent conflicts

**Assertions:**
- stdout/stderr parsing for injection verification
- Test agent polling: `test_agent.wait_for_num_traces(N)`
- Telemetry validators via `assert_apm_telemetry` fixture
- Custom matchers: `DictIncludes`, `AnyStr`, `RegexMatches`

---

## CI/CD

### Pipeline Overview

**GitLab CI (primary):** `.gitlab-ci.yml`
- Stages: ci-image → build → sign → shared-pipeline → e2e
- Multi-arch: amd64 + arm64
- Windows builds via dedicated containers
- OCI packaging for datadog-installer

**GitHub Actions (secondary):** `.github/workflows/`
- `preload-unit-tests.yml`: formatting checks, linting, unit tests, code generation verification
- `releasenote.yml`: validates reno release notes
- `shellcheck.yml`: shell script linting

### PR Requirements

1. **Formatting passes:** `make fmt-check` (C + Go + Python)
2. **Unit tests pass:** `make test` (C + Go)
3. **Code generation up-to-date:** `make -C preload_go generate` produces no diff
4. **golangci-lint passes**
5. **Release note added** (or PR labeled `no-releasenote`)
6. **Code review** from `@DataDog/injection-platform` (CODEOWNERS)

### PR Template

PRs must include:
- **Overview** — purpose of the change
- **Jira Link** — `INPLAT-XXX` ticket reference
- **Changes** — description of modifications
- **Testing** — how changes were verified

### Release Notes

```bash
make release-notes                       # Interactive creation
reno new "<description>"                 # Manual creation
```

Release notes go in `releasenotes/notes/`. CI validates their presence and YAML syntax.

---

## Common Tasks

### Adding Support for a New Language

1. **C layer:** Create `src/lang/<language>/lang.c` implementing `language_operations` struct
2. **Go layer:** Create `preload_go/processor/<language>.go` implementing `Processor` interface
3. **Register:** Add to `processor.All` slice in `preload_go/processor/processor.go`
4. **Tests:** Add C unit tests in `src/test/`, Go tests in processor package, Python integration tests in `test/test_<language>.py`

### Modifying Workload Selection Policies

1. Edit `src/workload_selection_hardcoded.json`
2. Run `make build-c` (regenerates `workload_selection_hardcoded.h` via FlatBuffers converter)
3. Verify with `make test-c`

### Debugging Injection

- Set `DD_APM_INSTRUMENTATION_DEBUG=true` for verbose stderr logging
- Set `DD_INSTRUMENT_SERVICE_WITH_APM=false` to disable injection
- Check `/etc/ld.so.preload` contains path to `launcher.preload.so`
- Logs include PID, language detection, policy evaluation, env vars set

---

## Rules

- Run `make fmt-check` before committing — CI enforces formatting for C (clang-format), Go (gofmt+goimports), and Python (ruff)
- Run `make test` to validate changes — C tests use ASan/UBSan, Go tests report coverage
- After modifying Go code, verify code generation is current: `make -C preload_go generate`
- After modifying `src/workload_selection_hardcoded.json`, rebuild to regenerate the FlatBuffers header
- Add a release note for user-visible changes: `reno new "<description>"` (or label PR `no-releasenote`)
- Do not add `Co-Authored-By` lines to commit messages
- C code uses arena allocation — no raw malloc/free
- C error handling uses the `result` type (`is_error()` / `is_ok()`)
- Go error handling uses custom error types with `Unwrap()` for chaining
- Go logging uses `go.uber.org/zap` (structured, passed via config)
- C logging uses `DD_LOG_ERROR/WARNING/INFO/DEBUG` macros

## File Conventions

- **Commit style:** conventional commits (`feat:`, `fix:`, `chore(ci):`)
- **Column limit:** 100 chars (C), default (Go), no explicit limit (Python)
- **Header guards:** `#pragma once` (C)
- **Build tags:** `//go:build linux` (Go)
