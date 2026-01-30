# C Unit Tests

This directory contains unit tests for the C injection library using the utest framework.

## Test Structure

- `test_*.c` - Individual test files
- `test_main.c` - Test runner entry point  
- `test.h` - Test framework header
- `utest/utest.h` - utest framework
- `utils/` - Test utility functions

## Building Tests with Bazel

The tests have been configured with Bazel targets. To build and run tests:

```bash
# Build all tests
bazel build //src/test:all_tests

# Build a specific test
bazel build //src/test:test_arena

# Run a specific test
bazel test //src/test:test_arena

# Run all tests
bazel test //src/test:all_tests
```

## Required System Libraries

The tests require the following system libraries to be installed:

- **libpolicies** - Policy evaluation library (from dd-policy-engine)
- **libcurl** - HTTP client library
- **libmjson** - JSON library
- **libpcre2-8** - Regular expression library (for test utilities)
- **libbacktrace** - Stack trace library (Linux only)

### Installing Dependencies (Ubuntu/Debian)

```bash
sudo apt-get install libcurl4-openssl-dev libpcre2-dev
```

Note: `libpolicies`, `libmjson`, and `libbacktrace` may need to be built from source or installed from custom repositories.

## Available Tests

- test_arena - Memory arena allocator tests
- test_arena_str - String arena tests  
- test_config - Configuration tests
- test_configuration - Configuration parsing tests
- test_envs - Environment variable tests
- test_java_eval - Java evaluation tests
- test_lang_* - Language detection tests (dotnet, java, nodejs, php, python, ruby)
- test_languages - Multi-language tests
- test_logging - Logging functionality tests
- test_platform - Platform detection tests
- test_process - Process handling tests
- test_python_eval - Python evaluation tests
- test_strings - String utility tests
- test_telemetry_client - Telemetry client tests
- test_uuid - UUID generation tests
- test_versions - Version handling tests
- test_workload_selection - Workload selection tests

## Windows Tests

Windows-specific tests are located in `windows/` subdirectory.
