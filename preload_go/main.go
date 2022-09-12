package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	inEnvp := os.Environ()
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "should have at least 2 args (guid, filename); exiting")
		os.Exit(1)
	}
	guid := os.Args[1]
	inFilename := os.Args[2]
	inArgs := os.Args[3:]

	fmt.Fprintln(os.Stderr, "in process", guid, inFilename, inArgs, inEnvp)

	updates, err := Parser(inFilename, inArgs)
	fmt.Fprintf(os.Stderr, "%#v\n", updates)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	outArgs := updates.Args
	outFilename := updates.FileName
	outEnvp := append(inEnvp, updates.Envs...)

	// write output file
	writeFile(guid, outFilename, outArgs, outEnvp)
}

func writeFile(guid string, outFilename string, outArgs []string, outEnvp []string) {
	file, err := os.Create("/tmp/dd_process_info_" + guid)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	defer file.Close()
	w := bufio.NewWriter(file)
	w.WriteString(outFilename)
	w.WriteRune('\n')
	w.WriteString(strconv.Itoa(len(outArgs)))
	w.WriteRune('\n')
	for _, v := range outArgs {
		w.WriteString(v)
		w.WriteRune('\n')
	}
	w.WriteString(strconv.Itoa(len(outEnvp)))
	w.WriteRune('\n')
	for _, v := range outEnvp {
		w.WriteString(v)
		w.WriteRune('\n')
	}
	w.Flush()
}
