# Datadog auto-injection runc shim

## How it works

When a Docker container is launched, a program called `runc` is responsible for creating the 
container and starting the process. This program implements a standard set of command line options (the OCI Runtime Specification: 
https://github.com/opencontainers/runtime-spec/blob/main/runtime.md). Docker provides a way to override the default 
`runc` process. The Datadog auto-injection shim is registered as the default runtime with Docker. On launch, it looks 
for `runc` in the PATH. For every command other than `create` it simply calls `runc`.

The [datadog-installer setups the runc](https://github.com/DataDog/datadog-agent/blob/3349783be0cefc71f9187d8d3b277622364bf8ec/pkg/fleet/installer/service/docker.go#L35-L74).
The following commands can be use to enable manually docker instrumentation.

```bash
sudo datadog-installer apm instrument docker
sudo datadog-installer apm uninstrument docker
```

When the `create` command is invoked, the shim uses the provided container bundle information to find the `config.json` file 
that holds the configuration information for the container and loads it into memory. 

The arguments and commandline are left unchanged. Two mounts are added.
The first is the mount that contains the tracer libraries and the preload library. 
The second adds an `/etc/ld.so.preload` file to the container. The contents of the file are the name of the preload 
library. This enables preloading for any process launched by the processes specified on the command line. 
In addition the LD_PRELOAD env variable is added to allow instrumenting musl programs.
