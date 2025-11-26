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

## Dependencies

- kernel32.lib (implicitly links to kernel32.dll and ntdll.dll)
- No other external dependencies