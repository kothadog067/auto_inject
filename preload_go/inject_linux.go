// go:build linux

package preload_go

import (
	"fmt"
	"io"
	"os"
)

func GetParentCmd(ppid int) (string, error) {
	return os.Readlink(fmt.Sprintf("/proc/%v/exe", ppid))
}

func GetParentArgs(ppid int) ([]string, error) {
	parentArgFile, err := os.Open(fmt.Sprintf("/proc/%v/cmdline", os.Getppid()))
	if err != nil {
		return nil, err
	}
	defer parentArgFile.Close()
	rawArgs, err := io.ReadAll(parentArgFile)
	if err != nil {
		return nil, err
	}
	return parseNullSeparatedBytes(rawArgs), nil
}

func GetParentEnvs(ppid int) ([]string, error) {
	parentEnvFile, err := os.Open(fmt.Sprintf("/proc/%v/environ", ppid))
	if err != nil {
		return nil, err
	}
	defer parentEnvFile.Close()
	rawEnvs, err := io.ReadAll(parentEnvFile)
	if err != nil {
		return nil, err
	}
	return parseNullSeparatedBytes(rawEnvs), nil
}
