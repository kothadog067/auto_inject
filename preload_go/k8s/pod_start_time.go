package k8s

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/datadog/preload_go/telemetry/series"
)

// https://datadoghq.atlassian.net/browse/INPLAT-259
const initContainerFileNamePrefix = "c-init-time."

// ContainerEndTime represents a timestamp for when a container finished
// executing.
type ContainerEndTime struct {
	Name string
	Time time.Time
}

// PodStartupTimes holds the information necessary to produce a metrics
// series.
type PodStartupTimes struct {
	InjectStartTime   time.Time
	ContainerEndTimes []ContainerEndTime
}

// Options is the configuration for pod startup times.
//
// It is possible to inject implementations of global
// functions here.
type Options struct {
	Dir        string
	EnvVarName string

	EnvLookupFunc func(string) (string, bool)
	GlobFunc      func(string) ([]string, error)
	ReadFileFunc  func(string) ([]byte, error)
}

func (o *Options) env(name string) (string, bool) {
	return orFunc(o.EnvLookupFunc, os.LookupEnv)(name)
}

func (o *Options) glob(dir string) ([]string, error) {
	return orFunc(o.GlobFunc, filepath.Glob)(
		filepath.Join(dir, initContainerFileNamePrefix+"*"),
	)
}

func (o *Options) readFile(name string) ([]byte, error) {
	return orFunc(o.ReadFileFunc, os.ReadFile)(
		name,
	)
}

// StartupTimeData fetches the data from the filesystem.
// Errors out if the data is invalid.
func GetPodStartupTimes(o Options) (*PodStartupTimes, error) {
	injectStartTime, ok := o.env(o.EnvVarName)
	if !ok {
		return nil, fmt.Errorf("missing %s", o.EnvVarName) // N.B. When there's no env var for INJECT this is invalid
	}

	files, err := o.glob(o.Dir)
	if err != nil {
		return nil, fmt.Errorf("could not glob dir: %w", err)
	}

	startAt, err := parseTimestamp(injectStartTime)
	if err != nil {
		return nil, fmt.Errorf("invalid start time %s", injectStartTime)
	}

	cutPrefix := filepath.Join(o.Dir, initContainerFileNamePrefix)
	times := make([]ContainerEndTime, len(files))

	i := 0
	for _, fileName := range files {
		name, ok := strings.CutPrefix(fileName, cutPrefix)
		if !ok {
			return nil, fmt.Errorf("glob returned bad filename %s", name)
		}

		contents, err := o.readFile(fileName)
		if err != nil {
			return nil, fmt.Errorf("error reading %s: %w", fileName, err)
		}

		t, err := parseTimestamp(string(contents))
		if err != nil {
			return nil, fmt.Errorf("error parsing time in %s: %w", fileName, err)
		}

		times[i] = ContainerEndTime{
			Name: name,
			Time: t,
		}
		i++
	}

	if i == 0 {
		return nil, fmt.Errorf("no container files")
	}

	times = times[:i]
	slices.SortFunc(times, func(a, b ContainerEndTime) int {
		return a.Time.Compare(b.Time)
	})

	return &PodStartupTimes{
		InjectStartTime:   startAt,
		ContainerEndTimes: times,
	}, nil
}

// Series produces the metrics series for inject latency for
// kubernets pod startupt time.
//
//   - inject.latency.init_container
//     is the time it takes for the init container to finish.
//   - inject.latency.end_to_end
//     is "now" - InjectStartTime
//   - inject.latency.baseline
//     is end to end time subtracting how much time we spent in the init containers
//
// Metrics are defined here:
// https://github.com/DataDog/dd-go/blob/prod/trace/apps/tracer-telemetry-intake/telemetry-metrics/static/common_metrics.json#L437C10-L484
func (ts *PodStartupTimes) Series(now time.Time) []series.Series {
	var (
		numContainers = len(ts.ContainerEndTimes)
		ss            = make([]series.Series, numContainers+2)
		endToEnd      = now.Sub(ts.InjectStartTime)
		containersTag = series.WithTags(
			fmt.Sprintf("num_init_containers:%d", numContainers),
		)

		lastTime           = ts.InjectStartTime
		totalContainerTime time.Duration
	)

	for i, c := range ts.ContainerEndTimes {
		duration := c.Time.Sub(lastTime)
		ss[i] = series.New("inject.latency.init_container",
			series.WithDuration(duration),
			series.WithTags("container_name:"+c.Name),
		)

		totalContainerTime = totalContainerTime + duration
		lastTime = c.Time
	}

	ss[numContainers] = series.New("inject.latency.end_to_end",
		series.WithDuration(endToEnd),
		containersTag)

	ss[numContainers+1] = series.New("inject.latency.baseline",
		series.WithDuration(endToEnd-totalContainerTime),
		containersTag)

	return ss
}

func parseTimestamp(in string) (time.Time, error) {
	t, err := strconv.ParseInt(strings.TrimSpace(in), 10, 64)
	if err != nil {
		return time.Time{}, err
	}

	return time.Unix(t, 0), nil
}

func orFunc[F func(T) (R1, R2), T, R1, R2 any](f, d F) F {
	if f == nil {
		return d
	}
	return f
}

/*
==> /opt/datadog-packages/datadog-apm-inject/c-init-time.datadog-init-apm-inject <==
1733514975

==> /opt/datadog-packages/datadog-apm-inject/c-init-time.datadog-lib-dotnet-init <==
1733515029

==> /opt/datadog-packages/datadog-apm-inject/c-init-time.datadog-lib-java-init <==
1733514977

==> /opt/datadog-packages/datadog-apm-inject/c-init-time.datadog-lib-js-init <==
1733514985

==> /opt/datadog-packages/datadog-apm-inject/c-init-time.datadog-lib-python-init <==
1733515023

==> /opt/datadog-packages/datadog-apm-inject/c-init-time.datadog-lib-ruby-init <==
1733515049

DD_INJECT_START_TIME
1733514974
*/
