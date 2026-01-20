# Agent Guidelines

## Build System

**CRITICAL**: All compilation MUST happen through the Makefile.

### Rules

1. **Always use `make` commands** for building and testing:
   - `make build` - Build the shared object
   - `make test` - Build and run tests
   - `make clean` - Clean build artifacts

2. **Never invoke compilers directly** (gcc, clang, etc.) unless:
   - Explicitly instructed by the user
   - The Makefile itself is broken and needs debugging

3. **Never construct manual compilation commands** to bypass the Makefile

