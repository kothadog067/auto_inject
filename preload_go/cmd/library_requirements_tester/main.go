package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"regexp"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/xeipuuv/gojsonschema"

	"github.com/datadog/preload_go/libraryrequirements"
)

//go:embed testdata/requirements_schema.json
var schema string

var testBlock = flag.String("block", "", "Path to the test patterns that should be blocked")
var testAllow = flag.String("allow", "", "Path to the test patterns that should not be blocked")

type DenyListTester struct {
	Name     string     `json:"name"`
	FilePath string     `json:"filepath"`
	Args     []string   `json:"args"`
	Envars   []string   `json:"envars"`
	Host     HostTester `json:"host"`
}

type HostTester struct {
	Os   string `json:"os"`
	Arch string `json:"arch"`
	Libc string `json:"libc"`
}

func readTester(path string) ([]DenyListTester, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	tester := []DenyListTester{}
	err = json.Unmarshal(data, &tester)
	if err != nil {
		return nil, err
	}

	// Map the OS and architecture to the value used internally
	for key := range tester {
		test := &tester[key]
		switch test.Host.Arch {
		case "x86":
			test.Host.Arch = "386"
		case "x64":
			test.Host.Arch = "amd64"
		}
		switch test.Host.Os {
		case "macos":
			test.Host.Os = "darwin"
		}
	}

	return tester, nil
}

func main() {
	flag.Parse()

	if len(os.Args) < 2 {
		Error("Usage: library_requirements_tester [Options] <path_to_requirements>")
		flag.PrintDefaults()
		os.Exit(1)
	}

	// Load the requirements.json file
	requirementsJsonPath := os.Args[len(os.Args)-1]
	Info("Reading requirements json from : %s...\n", requirementsJsonPath)

	requirementsData, err := os.ReadFile(requirementsJsonPath)
	if err != nil {
		ErrorAndExit("error reading requirements.json file: %v\n", err)
	}

	// Compare against schema
	Info("Validating requirements.json using JsonSchema...\n")
	schemaLoader := gojsonschema.NewStringLoader(schema)
	documentLoader := gojsonschema.NewBytesLoader(requirementsData)
	validationResult, err := gojsonschema.Validate(schemaLoader, documentLoader)

	if err != nil {
		ErrorAndExit("error validating schema: %v\n", err)
	}
	if validationResult.Valid() {
		Info("✔ The document is valid\n")
	} else {
		Error("The document failed validation. see errors:\n")
		for _, err := range validationResult.Errors() {
			Error("- %s\n", err)
		}
		os.Exit(1)
	}

	Info("Parsing requirements json...\n")
	libDeny, err := libraryrequirements.ParseRequirements(requirementsData)
	if err != nil {
		ErrorAndExit("error parsing requirements.json file: %v\n", err)
	}

	if *testBlock == "" && *testAllow == "" {
		ErrorAndExit("error: must provide at least one of -block or -allow flag\n")
	}

	// Do up-front validation of the various patterns
	// look for a backslash followed by anything that is not a question mark or asterisk
	// or a backslash at the end of the string
	invalidWildcardRegex := regexp.MustCompile(`\\([^\\?*]|$)`)
	patternErrors := false

	for i, deny := range libDeny.DenyList {
		for j, cmd := range deny.Commands {
			if !doublestar.ValidatePattern(cmd) {
				patternErrors = true
				Error("FAIL❌: Invalid command pattern '%s' in deny.%d.cmds.%d (ID: %s)\n", cmd, i, j, deny.Id)
			}
		}

		for envar := range deny.EnvVars {
			if invalidWildcardRegex.MatchString(envar) {
				patternErrors = true
				Error("FAIL❌: Invalid envar key pattern '%s' in deny.%d.envars (ID: %s)\n", envar, i, deny.Id)
			}
		}

		for j, arglist := range deny.ArgumentLists {
			for k, arg := range arglist.Arguments {
				if invalidWildcardRegex.MatchString(arg) {
					patternErrors = true
					Error("FAIL❌: Invalid arg key pattern '%s' in deny.%d.args.%d.%d (ID: %s)\n", arg, i, j, k, deny.Id)
				}
			}
		}
	}

	if patternErrors {
		os.Exit(1)
	}

	// load the block/allow lists
	Info("Reading block test json from : %s...\n", *testBlock)
	var blockData []DenyListTester
	if *testBlock != "" {
		blockData, err = readTester(*testBlock)
		if err != nil {
			ErrorAndExit("error parsing block test json: %v\n", err)
		}
	}

	Info("Reading allow test json from : %s...\n", *testAllow)
	var allowData []DenyListTester
	if *testAllow != "" {
		allowData, err = readTester(*testAllow)
		if err != nil {
			ErrorAndExit("error parsing allow test json: %v\n", err)
		}
	}

	blockTestCount := len(blockData)
	Info("Found %d test block patterns\n", blockTestCount)

	allowTestCount := len(allowData)
	Info("Found %d test allow patterns\n", allowTestCount)

	blockFailCount := 0
	allowFailCount := 0
	Info("\nTesting block patterns...\n")

	for _, test := range blockData {
		osInfo := libraryrequirements.OsInfo{
			OS:   test.Host.Os,
			Arch: test.Host.Arch,
			Libc: libraryrequirements.LibC(test.Host.Libc),
		}
		info := libraryrequirements.RequirementArgs{
			FileName: test.FilePath,
			Args:     test.Args,
			Envs:     test.Envars,
			Os:       osInfo,
		}

		hostSupported, hostErr := libDeny.SupportedHost(osInfo)
		ignore, id := libDeny.IgnoreCommand(info)

		testName := test.Name
		if testName == "" {
			testName = fmt.Sprint(test)
		}

		if hostSupported && !ignore {
			blockFailCount += 1
			Error("FAIL❌: hostSupported: true, ignore: false | %s\n", testName)
		} else {
			Info("PASS✔: hostSupported: %t (rule: %s), ignore: %t (id: %s) | %s\n", hostSupported, hostErr, ignore, id, testName)
		}
	}

	Info("\nTesting allowed patterns...\n")
	for _, test := range allowData {
		osInfo := libraryrequirements.OsInfo{
			OS:   test.Host.Os,
			Arch: test.Host.Arch,
			Libc: libraryrequirements.LibC(test.Host.Libc),
		}
		info := libraryrequirements.RequirementArgs{
			FileName: test.FilePath,
			Args:     test.Args,
			Envs:     test.Envars,
			Os:       osInfo,
		}

		hostSupported, hostErr := libDeny.SupportedHost(osInfo)
		ignore, id := libDeny.IgnoreCommand(info)

		testName := test.Name
		if testName == "" {
			testName = fmt.Sprint(test)
		}

		if hostSupported && !ignore {
			Info("PASS✔: hostSupported: true, ignore: false | %s\n", testName)
		} else {
			allowFailCount += 1
			Error("FAIL❌: hostSupported: %t (rule: %s), ignore: %t (id: %s) | %s\n", hostSupported, hostErr, ignore, id, testName)
		}
	}

	Info("\nResults:\n")
	Info("Block test passed %d/%d:\n", blockTestCount-blockFailCount, blockTestCount)
	Info("Allow test passed %d/%d:\n", allowTestCount-allowFailCount, allowTestCount)

	if blockFailCount > 0 || allowFailCount > 0 {
		ErrorAndExit("\nFailed validation of requirements.json with allow and block lists specs\n")
	}
}

func Info(format string, a ...any) {
	_, _ = fmt.Fprintf(os.Stdout, format, a...)
}

func Error(format string, a ...any) {
	log.Printf(format, a...)
}

func ErrorAndExit(format string, a ...any) {
	log.Fatalf(format, a...)
}
