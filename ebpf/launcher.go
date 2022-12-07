package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"sync"
	"syscall"

	"github.com/cilium/ebpf/btf"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/link"
)

/*
How this will work:

Look at techniques in https://blog.tofile.dev/2021/08/01/bad-bpf.html, particularly "Sudo lie to me" and "Hiding Processes, Hijacking execve"
eBPF maps are described at https://prototype-kernel.readthedocs.io/en/latest/bpf/ebpf_maps.html

- eBPF code will intercept execve
  - In this intercept, we look at the process being launched
  - If the environment variable DD_NO_AUTO_TRACE is set, ignore
  - If it's java, then we put the process name (full path) into an eBPF map with the key being:
    - PID
	- PID is the PID for the process
    - The value of PID is the name of the process (full path)
  - For other languages, we'll figure something out (this is a Java POC)
  - We then change the process name from what was passed in to /l, which is a hard link to our launcher process
- in launcher application
  - read from the eBPF map to get PID (process knows its own PID)
  - pull the arguments that were passed in to launcher (should have been the same arguments originally sent to the process being intercepted)
  - add a new argument that includes the java agent
  - set up environment variables for the agent
  - launch the process with the desired environment variables, the original arguments, DD_NO_AUTO_TRACE set to Y, and the java agent argument
*/

// $BPF_CLANG and $BPF_CFLAGS are set by the Makefile.
//go:generate go run github.com/cilium/ebpf/cmd/bpf2go -cc $BPF_CLANG -cflags $BPF_CFLAGS -strip llvm-strip-12 launcher launcher.ebpf.c -- -I./headers

func main() {
	// check the name that it's launched with decide to either install ebpf or launch a process
	name := os.Args[0]
	if name == "/l" {
		launch()
	} else {
		install()
	}
}

const fd_filename = "/tmp/tracer_fd"

func install() {
	// Allow the current process to lock memory for eBPF resources.
	//if err := rlimit.RemoveMemlock(); err != nil {
	//	log.Fatal(err)
	//}

	// Load pre-compiled programs and maps into the kernel.
	objs := launcherObjects{}
	if err := loadLauncherObjects(&objs, nil); err != nil {
		log.Fatalf("loading objects: %v", err)
	}
	defer objs.Close()

	// create the map for communication
	// todo maybe create map in the c code and get reference to it via bpfObjects? have to get that working first...
	m, err := ebpf.NewMap(&ebpf.MapSpec{
		Name:       "pid_cmd",
		Type:       ebpf.Hash,
		KeySize:    4,
		ValueSize:  256,
		MaxEntries: 256,
		Key:        &btf.Int{Size: 4},
		Value: &btf.Array{
			Type:   &btf.Int{Size: 1, Encoding: btf.Char},
			Nelems: 256,
		},
	})
	if err != nil {
		panic(err)
	}

	// write FD to file so it can be used by launchers
	f, err := os.Open(fd_filename)
	if err != nil {
		panic(err)
	}
	_, err = fmt.Fprintf(f, "%d", m.FD())
	if err != nil {
		panic(err)
	}
	err = f.Close()
	if err != nil {
		panic(err)
	}

	// Open a Kprobe at the entry point of the kernel function and attach the
	// pre-compiled program. Each time the kernel function enters, the program
	// will increment the execution counter by 1. The read loop below polls this
	// map value once per second.
	tp, err := link.Tracepoint("syscalls", "sys_enter_execve", objs.HandleExecveEnter, &link.TracepointOptions{Cookie: uint64(m.FD())})
	if err != nil {
		log.Fatalf("opening Tracepoint: %s", err)
	}
	defer tp.Close()

	// wait for control-C
	c := make(chan os.Signal)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		// wait for an interrupt
		<-c
	}()
	wg.Wait()
	os.Remove(fd_filename)
}

func launch() {
	pid := os.Getpid()
	data, err := os.ReadFile(fd_filename)
	if err != nil {
		log.Fatal(err)
	}
	fd, err := strconv.Atoi(string(data))
	if err != nil {
		log.Fatal(err)
	}
	m, err := ebpf.NewMapFromFD(fd)
	if err != nil {
		log.Fatal(err)
	}

	procName, err := m.LookupBytes(pid)
	if err != nil {
		log.Fatal(err)
	}
	m.Delete(fd)

	args := make([]string, 0, len(os.Args))
	args[0] = "-javaagent:/tmp/dd-java-agent.jar"
	copy(args[1:], os.Args[1:])

	cmd := exec.Command(string(procName), args...)
	cmd.Env = append(os.Environ(), "DD_NO_AUTO_TRACE=Y")
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
