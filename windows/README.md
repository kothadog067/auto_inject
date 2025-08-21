# Test DLL

A simple DLL for injection testing that only depends on ntdll and kernel32.dll.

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

## Dependencies

- kernel32.lib (implicitly links to kernel32.dll and ntdll.dll)
- No other external dependencies

## Usage

This DLL contains only a minimal DllMain function that handles all standard DLL entry points but performs no operations. It's designed specifically for testing DLL injection mechanisms.

The DLL will return TRUE for all attachment/detachment events and can be safely injected into target processes for testing purposes.
