# dd-inject DLL

The dll that the injection kernel driver loads into all newly created processes.

## Building

```powershell
cmake -B build --preset windows .
cmake --build build -j
```

To install the DLL 
```powershell
cmake --install install --prefix dist
```

The DLL will be place in `dist/lib/`

### Building on Linux/MacOS
To cross-compile from linux:
```shell
./../scripts/install-xwin-toolchain.py --output-dir $(pwd)/xwin-toolchain
cmake -B build --preset xwin-clang-x86_64 .
```

## Regenerating workload_selection_hardcoded.h

If you need to regenerate the `workload_selection_hardcoded.h` header after modifying the `workload_selection_hardcoded.json`, run from the `src/windows/` directory:

```powershell
cd ../../tools/json_to_hardcoded_fb_policies
go run main.go ../../src/windows/workload_selection_hardcoded.json ../../src/windows/workload_selection_hardcoded.h
```

## Integration tests

Integration tests are located in `test/windows/`. Make sure to build the DLL and injector tool first.

### Setup

Create a virtual environment and install dependencies:

```powershell
# Install uv if not already installed
# See https://docs.astral.sh/uv/getting-started/installation/
powershell -ExecutionPolicy ByPass -c "irm https://astral.sh/uv/install.ps1 | iex"

# Install dependencies (from project root)
cd ..\..
uv sync
cd src\windows
```

### Running Tests

Navigate to the test directory:

```powershell
cd test\windows
```

Run all tests:

```powershell
# Adjust paths based on your build directory
# If using Visual Studio (out/build/msvc-dev-vs):
pytest . -v -s `
  --dll-path="..\..\src\windows\out\build\msvc-dev-vs\Debug\ddinjector_x64.dll" `
  --detour-injector="..\..\src\windows\out\build\msvc-dev-vs\tools\injector\Debug\runWithDll.exe"
```

Note: The exact paths depend on your build configuration and generator.

## Dependencies

- kernel32.lib (implicitly links to kernel32.dll and ntdll.dll)
- No other external dependencies