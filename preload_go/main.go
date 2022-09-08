package main

// extern int execve(const char* filename, char* const argv[], char* const envp[]);
// #cgo LDFLAGS: -ldl
import "C"
import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

//export my_execve
func my_execve(filename *C.char, argv **C.char, argvLen C.int, envp **C.char, envpLen C.int) C.int {
	argvSlice := makeStringSlice(argv, argvLen)
	envpSlice := makeStringSlice(envp, envpLen)
	filenameString := C.GoString(filename)
	fmt.Fprintln(os.Stderr, "in my_execve", filenameString, argvSlice, envpSlice)

	updates, err := Parser(filenameString, argvSlice)
	fmt.Fprintf(os.Stderr, "%#v\n", updates)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return -1
	}

	argvSlice = updates.Args
	filenameString = updates.FileName
	envpSlice = append(envpSlice, updates.Envs...)

	fmt.Fprintln(os.Stderr, "Sending...", filenameString, argvSlice, envpSlice)
	if err := syscall.Exec(filenameString, argvSlice, envpSlice); err != nil {
		return -1
	}
	return 0
}

func makeStringSlice(in **C.char, inLen C.int) []string {
	fmt.Fprintln(os.Stderr, "in makeStringSlice")
	fmt.Fprintln(os.Stderr, in, inLen)
	inSlice := unsafe.Slice(in, int(inLen))
	var out []string
	for _, v := range inSlice {
		s := C.GoString(v)
		fmt.Fprintln(os.Stderr, v, s)
		out = append(out, s)
	}
	fmt.Fprintln(os.Stderr, "exiting makeStringSlice")
	return out
}

func main() {}
