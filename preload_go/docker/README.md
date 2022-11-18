# Datadog auto-injection runc shim

## Background

On Linux, the system call `execve` is responsible for launching a process. The preload library technique 
(https://github.com/DataDog/auto_inject) runs code before `execve` launches the process. This allows us to examine 
the command line, determine what language the process is written in, and add tracer configuration information to 
the command line and environment variables. 

This approach works well with services that are running directly on a host machine, but it has some limitations when
working with services running in containers. First, we need to make the preload library, the tracer libraries, and a 
Unix Domain Socket available to the service. This requires adding a mount to the launch configuration for the service's
container. 

Second, and more importantly, there are situations where a container will not invoke the preload library. Docker uses
a program called `runc` to manage containers, which includes launching the initial process within the container. Like 
Docker, `runc` is written in Go, and programs written in Go are statically linked. They invoke `execve` directly and don't
use the `ld.so` or `ld-linux.so` shared libraries as a wrapper. That means they don't see the preload library.

By default, the ENTRYPOINT for a Docker container is set to `sh -c`. If the ENTRYPOINT isn't changed, and the process is
specified via the CMD directive, the preload library works, because `sh` is dynamically linked and its call to `execve` 
will be instrumented by the preload library.

However, if the ENTRYPOINT for a container is set to something other than `sh -c` (such as `dumb-init` or 
the service itself), then there's no chance for the preload library to run, preventing the tracer library instrumentation
from being added.

## How it works

As mentioned earlier, when a Docker container is launched, a program called `runc` is responsible for creating the 
container and starting the process. This program implements a standard set of command line options (the OCI Runtime Specification: 
https://github.com/opencontainers/runtime-spec/blob/main/runtime.md). Docker provides a way to override the default 
`runc` process. The Datadog auto-injection shim is registered as the default runtime with Docker. On launch, it looks 
for `runc` in the PATH. For every command other than `create` it simply calls `runc`. 

When the `create` command is invoked, the shim uses the provided container bundle information to find the `config.json` file 
that holds the configuration information for the container and loads it into memory. 

It then looks at the command line for the container to see if it can find `java`, `node`, `nodemon`, `python`, 
`python3`, or `dotnet`. If it does, it updates the command line in the configuration to load the tracer library for 
the language, and adds any required environment variables as well. (currently the environment variables are hard-coded, 
a production version will get the environment variables from external configuration) It then adds a mount to the 
configuration which contains the tracer libraries. 

If none of the known language VMs are found on the command line, the arguments and environment variables are left 
unchanged, but two mounts are added. The first is the mount that contains the tracer libraries and the preload library. 
The second adds an `/etc/ld.so.preload` file to the container. The contents of the file are the name of the preload 
library. This enables preloading for any process launched by the processes specified on the command line. 

(One example is Tomcat; it is launched by running the `catalina.sh` shell script. Injecting the preload library allows 
the shell to instrument the Java process that it launches.)

After the configuration is updated, it is written back to disk and the shim invokes `runc`, which reads the modified
`config.json` file.

## Limitations

This does not address .NET processes that are launched by name instead of as a parameter to the `dotnet` CLR. Support 
for .NET programs that are launched by name will wait until external configuration is implemented and the name of the program 
can be explicitly specified by the user.

Also, neither this approach nor the preload library are able to instrument programs written in Go.

## Installation

### Prerequisites

The preload library,`launcher.preload.so`, a copy of `ld.so.preload`, a UDS named `apm.socket` and the tracer libraries
need to be installed in `/opt/datadog/inject` (except for the .NET tracer, which is installed in `/opt/datadog`). The
datadog-agent must also be installed and configured to communicate via the `/opt/datadog/inject/apm.socket` UDS. All
of these can be installed directly on the host machine, or mounted from a container that is started before any
monitored container.

### Global steps
Two files need to be installed: the `auto_inject_runc` binary and a configuration file. Both need to be installed
on the machine that is running Docker or Kubernetes. They cannot be installed in a container. First we build the binary:

Building the `auto_inject_runc` binary requires a recent version of the Go SDK (1.18 or higher).

- go build
- sudo cp auto_inject_runc /usr/local/bin/

Next, we add the configuration file. The file differs depending on the container management tool.

### Docker
- sudo cp daemon.json /etc/docker/
- sudo service docker restart

Note that installation 

### Kubernetes
TODO (need to override where containerd finds its runc)

Since Docker actually uses `runc` via `containerd`, it's entirely possible that
once this step is figured out, it will work for both Docker and k8s.

## Caveats
If you cannot configure docker/containerd and make it point at the runc shim, then you cannot use it. This probably
eliminates Fargate, but more research is needed to confirm.

## Todo 
- Remove NVidia code that we don't need
- Add Python support
- Figure out k8s setup (and see if it can be used for both Docker and k8s)
- Complete test coverage
- Build complete demo with preload library
- Add External Configuration management
- Build installer

## Credit
Portions of the code based on the NVidia Container Toolkit, which can be found at https://gitlab.com/nvidia/container-toolkit/container-toolkit
