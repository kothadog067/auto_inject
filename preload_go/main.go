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
	guid := os.Args[0]
	inFilename := os.Args[1]
	inArgs := os.Args[2:]

	// hard-code in the default one for now...
	p := Processor{ConfigReader: DefaultConfigReader{}}
	updates, err := p.Parser(ProcessInfo{FileName: inFilename, Args: inArgs, Envs: inEnvp})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	// write output file
	writeFile(guid, updates.FileName, updates.Args, updates.Envs)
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
