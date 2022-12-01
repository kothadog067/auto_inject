package main

import (
	"bufio"
	"context"
	"fmt"
	"github.com/datadog/preload_go"
	"os"
	"strconv"
)

// configSource is the env var that specifies where the config should be loaded from.
//
// The valid values are:
//
//   - REMOTE - load from remote config (not implemented yet)
//   - BLOB:URL - load from a blob store located at URL
//   - LOCAL:PATH - load from a local file located at PATH
//   - BASIC - use hard-coded default values
//   - OFF - (default) do nothing
//
// Values can be separated by semicolons to indicate multiple possible locations. The first one that
// returns without an error will be used. Configuration is never merged across configuration sources.
const configSource = "DD_CONFIG_SOURCES"

//go:generate go run ../deny_builder

func main() {
	ctx := context.Background()
	inEnvp := os.Environ()
	logger := PrintLogger{}
	if len(os.Args) < 3 {
		logger.Log("should have at least 2 args (guid, filename); exiting", map[string]any{})
		os.Exit(1)
	}
	guid := os.Args[0]
	inFilename := os.Args[1]
	inArgs := os.Args[2:]

	// check to see if the inFilename is on the deny list
	if preload_go.Deny(inFilename) {
		// write output file and exit
		err := writeFile(guid, inFilename, inArgs, inEnvp)
		if err != nil {
			logger.Log("error when writing file", map[string]any{"err": err})
			os.Exit(1)
		}
		os.Exit(0)
	}

	cr := preload_go.BuildConfigReader(os.Getenv(configSource))
	if cr == nil {
		// write output file and exit
		err := writeFile(guid, inFilename, inArgs, inEnvp)
		if err != nil {
			logger.Log("error when writing file", map[string]any{"err": err})
			os.Exit(1)
		}
		os.Exit(0)
	}

	p := preload_go.Processor{ConfigReader: cr}
	updates, err := p.Parser(ctx, preload_go.ProcessInfo{FileName: inFilename, Args: inArgs, Envs: inEnvp})
	if err != nil {
		logger.Log("error when parsing", map[string]any{"err": err})
	}

	// write output file
	err = writeFile(guid, updates.FileName, updates.Args, updates.Envs)
	if err != nil {
		logger.Log("error when writing file", map[string]any{"err": err})
		os.Exit(1)
	}
}

func writeFile(guid string, outFilename string, outArgs []string, outEnvp []string) error {
	file, err := os.Create("/tmp/dd_process_info_" + guid)
	if err != nil {
		return err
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
	return nil
}

type PrintLogger struct{}

func (pl PrintLogger) Log(message string, fields map[string]any) {
	fmt.Fprintf(os.Stderr, "%s: %v\n", message, fields)
}
