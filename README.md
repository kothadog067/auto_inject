# Auto-injection experiments

This repo is for exploring ways to automatically inject tracers into customer processes.

There are two methods being explored: using eBPF and using LD_PRELOAD.

The eBPF approach is still not-functional.

The LD_PRELOAD approach needs testing and review, but might be close to an alpha stage, possibly an RFC should be written.

Both approaches are Linux-only at this time.

To set up:

0. Create a Linux instance.
1. Install a datadog agent on it.
2. Download the Java tracer library and put it in `/tmp`
3. `git clone` this project.
4. `cd ld_preload`
5. `gcc -std=c99 -o launcher.preload.so -shared launcher.preload.c -Wall -Wfatal-errors -fPIC -g -ldl`
6. you can launch a shell with `LD_PRELOAD=./launcher.preload.so sh` and run `java` and `ls` commands, see the injection happening
7. alternatively, you can edit `/etc/ld.so.preload`, add the full path to `launcher.preload.so` to it. Close your current shell and launch a new session.

TODO:
1. Test with the datadog agent and a non-trivial Java process
2. Get this C code reviewed
3. Get an RFC written to gather feeback
4. Figure out how to integrate this with the datadog agent so the .so is installed by it.
5. Add additional languages/configurations