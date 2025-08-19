# Test DLL

A simple DLL for injection testing that only depends on ntdll and kernel32.dll.

## Building

This DLL can be built using Visual Studio:

1. Open the solution file `test_dll.vcxproj` in Visual Studio
2. Build the project for x64 Debug or Release configuration
3. The output DLL will be placed in the `x64/Debug/` or `x64/Release/` directory

## Dependencies

- kernel32.lib (implicitly links to kernel32.dll and ntdll.dll)
- No other external dependencies

## Usage

This DLL contains only a minimal DllMain function that handles all standard DLL entry points but performs no operations. It's designed specifically for testing DLL injection mechanisms.

The DLL will return TRUE for all attachment/detachment events and can be safely injected into target processes for testing purposes.