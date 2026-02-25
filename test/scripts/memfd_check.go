package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"os"
	"strings"
	"unsafe"
)

func envEquals(name, expected string) bool {
	if os.Getenv(name) == expected {
		return true
	}

	// Go may snapshot env vars before LD_PRELOAD constructors complete.
	// Fall back to libc getenv to check the current process environment.
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))
	value := C.getenv(cName)
	if value == nil {
		return false
	}

	return C.GoString(value) == expected
}

func main() {
	// Force cgo linkage so the resulting binary includes cgo runtime symbols.
	p := C.malloc(1)
	if p != nil {
		C.free(p)
	}

	if !envEquals("DD_INJECTION_ENABLED", "tracer") {
		fmt.Println("missing-env")
		return
	}

	memfdFilename := os.Getenv("MEMFD_FILENAME")
	pid := os.Getpid()
	fdDir := fmt.Sprintf("/proc/%d/fd", pid)
	fds, err := os.ReadDir(fdDir)
	if err != nil {
		fmt.Println("memfd-file-not-found")
		return
	}

	for _, fd := range fds {
		fdPath := fmt.Sprintf("%s/%s", fdDir, fd.Name())
		linkName, err := os.Readlink(fdPath)
		if err != nil {
			continue
		}
		if !strings.HasPrefix(linkName, memfdFilename) {
			continue
		}

		data, err := os.ReadFile(fdPath)
		if err != nil {
			continue
		}
		fmt.Print(string(data))
		return
	}

	fmt.Println("memfd-file-not-found")
}
