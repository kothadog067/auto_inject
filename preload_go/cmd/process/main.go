package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/datadog/preload_go"
)

// bucketURLEnv refers to the env var that the user should
// define to pull config from a blob store bucket
const bucketURLEnv = "DD_CONFIG_BUCKET_URL"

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
		writeFile(guid, inFilename, inArgs, inEnvp)
		os.Exit(0)
	}

	var cr preload_go.ConfigReader
	// check to see if we have a URL for the storage bucket in an env var. If so, use that config reader.
	if server, exists := os.LookupEnv(bucketURLEnv); exists {
		cr = preload_go.BucketConfigReader{Url: server}
	} else {
		cr = preload_go.MultiConfigReader{
			Logger: logger,
			CRs:    []preload_go.ConfigReader{preload_go.DocumentConfigReader{}, preload_go.DefaultConfigReader{}},
		}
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
