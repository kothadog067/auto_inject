// pytest-report-transform takes in the json output from pytest-json-report
// ( https://pypi.org/project/pytest-json-report/ ) and transforms it into
// a format suitable for submission to the feature-parity dashboard.

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
)

//const TODO = "delete me. This is a placeholder to make things compile."

// PyTestCase represents an individual test case. TestRun contains a slice of these.
type PyTestCase struct {
	NodeID   string   `json:"nodeid"`   // Not sure what this is. Appears to be a path and function name with parameters.
	LineNO   int      `json:"lineno"`   // Line number in the test file for the test
	Outcome  string   `json:"outcome"`  // "passed" / "failed"
	Keywords []string `json:"keywords"` // Bunch of crap tags. Not clear what all is in here.
}

// PyTestRun is the top-level json object output by the pytest-json-report
type PyTestRun struct {
	Created     float64                `json:"created"`     // Weird pytest date number thing for when the test was started.
	Duration    float64                `json:"duration"`    // self-explanatory
	ExitCode    int                    `json:"exitcode"`    // self-explanatory
	Root        string                 `json:"root"`        // Appears to be the directory from which the tests were run.
	Environment map[string]interface{} `json:"environment"` // Maybe should be map[string]string? unclear. Also not sure what's in here.
	Summary     struct {
		Passed    int `json:"passed"`    // self-explanatory
		Total     int `json:"total"`     // self-explanatory
		Collected int `json:"collected"` // what is this?
	} `json:"summary"` // Counts for test cases & success.
	Tests []PyTestCase `json:"tests"` // Slice of test cases from this run.
	/* These appear to be phases of the test and contain some info about them including stdout.
	   We probably don't need them since we can link back to the test so failing tests can be examined.

	   Setup struct{...}
	   Call struct{...}
	   Teardown struct{...}
	*/
}

// DashRunDependency is a dependency and its version used for a test.
// For instance if the test run uses agent 7.50.0, we will add a DashRunDependency for "agent" version "7.50.0".
type DashRunDependency struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// DashRunConfiguration just specifies the os and architecture used for the run.
type DashRunConfiguration struct {
	OS   string `json:"os"`
	Arch string `json:"arch"`
}

type DashTestCase struct {
	Path            string      `json:"path"`            // The "path" of the test including the class and function name. Comes from PyTestCase.NodeID.
	LineNumber      int         `json:"lineNumber"`      // Line number in the file at Path. Take from PyTestCase.LineNO.
	Outcome         string      `json:"outcome"`         // PyTestCase.Outcome
	TestDeclaration interface{} `json:"testDeclaration"` // Unclear what this is. Appears == null in the sample json payload.
	Details         string      `json:"details"`         // Contains things like associated Jira tickets, etc.
	Features        []int       `json:"features"`        // Features associated with this test case. Presumably from https://feature-parity.us1.prod.dog/#/. We likely don't need these right now.
	Description     string      `json:"description"`     // Just the test description. I don't see a way to pull this from the pytest json just yet, but would be useful to have.
}

type DashTestRun struct {
	RunURL             string               `json:"runUrl"`             // URL of the CI job this run represents, so it can be linked to from the dashboard.
	RunDate            float64              `json:"runDate"`            // Same weird pytest date float.
	Environment        string               `json:"environment"`        // The type of artifact being tested, e.g. "prod", "dev", "local"
	TestSource         string               `json:"testSource"`         // Human-readable word describing the repo, e.g. "auto_inject"
	Languages          []string             `json:"languages"`          // List of languages this test covers. One or more must be specified.
	Variant            string               `json:"variant"`            // String used to form the unique id for a test run. Sort of system_tests-specific, we'll probably just use "default" always.
	Scenario           string               `json:"scenario"`           // Like Variant above, this helps form the unique id of the run, and is sort of system_tests-specific. We may use this if tests can run in multiple environments, e.g. container vs host-based. Otherwise "default" is fine.
	TestedDependencies []DashRunDependency  `json:"testedDependencies"` // List of dependencies we used in this run.
	Configuration      DashRunConfiguration `json:"configuration"`      // Host OS and Arch for the run.
	Tests              []DashTestCase       `json:"tests"`              // Slice of all the test cases we ran and their results.
}

// TestSource is the testSource field in the outgoing payload. See DashTestRun.TestSource
const TestSource = "auto_inject"

// Variant is the hard-coded variant field in the outgoing payload. See DashTestRun.Variant.
const Variant = "default"

// Scenario is the hard-coded Scenario field in the outgoing payload. See DashTestRun.Scenario.
const Scenario = "single-step-injection"

var infile = flag.String("f", "", "If provided, read the specified file as input. Otherwise, read stdin.")
var outfile = flag.String("o", "", "If provided, write output to the specified file. Otherwise, write to stdout.")
var environment = flag.String("env", "unknown", "Specifies the environment field in the test run. Should be things like \"local\" or \"CI\".")
var url = flag.String("url", "", "When running in CI, pass the url to the job for the run.")
var operatingSystem = flag.String("os", "unknown", "The operating system under which the run was performed. e.g. \"Ubuntu_22\"")

func main() {
	flag.Parse()

	// set up our input and output streams
	in := os.Stdin
	out := os.Stdout
	if *infile != "" {
		inf, err := os.Open(*infile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to open %v: %v", *infile, err)
			os.Exit(1)
		}
		defer inf.Close()
		in = inf
	}
	if *outfile != "" {
		of, err := os.Open(*outfile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to open %v: %v", *outfile, err)
			os.Exit(1)
		}
		defer of.Close()
		out = of
	}

	// decode the pytest input
	d := json.NewDecoder(in)
	var run PyTestRun
	err := d.Decode(&run)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to decode input: %v\n", err)
		os.Exit(2)
	}

	dtr := transformPyTestRun(&run, nil, DashRunConfiguration{OS: *operatingSystem, Arch: runtime.GOARCH}, *url, *environment, Variant, Scenario)
	e := json.NewEncoder(out)
	err = e.Encode(dtr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to encode dashboard test run: %v\n", err)
		os.Exit(3)
	}
}

func transformPyTestRun(r *PyTestRun, deps []DashRunDependency, cfg DashRunConfiguration, url, environment, variant, scenario string) *DashTestRun {
	dtr := DashTestRun{
		RunURL:      url,
		RunDate:     r.Created,
		Environment: environment,
		TestSource:  TestSource,
		// TODO: eventually this needs to contain all the languages we're testing for.
		// It's not clear yet whether this is applicable to all test cases in a run, or if
		// some test cases cover different languages than others. We may need to break up the
		// tests or the pytest-json file into language-specific groups.
		//
		// "golang" is just a placeholder to get off and running with.
		Languages:          []string{"golang"},
		Variant:            variant,
		Scenario:           scenario,
		TestedDependencies: deps,
		Configuration:      cfg,
	}

	for _, t := range r.Tests {
		dtc := DashTestCase{
			Path:        t.NodeID,
			LineNumber:  t.LineNO,
			Outcome:     t.Outcome,
			Details:     "",      // TODO (link to Jira tickets)
			Features:    []int{}, // TODO (can we use features for "requirements" instead of jira?
			Description: "empty",
		}
		dtr.Tests = append(dtr.Tests, dtc)
	}
	return &dtr
}
