package k8s

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/telemetry/series"
)

// https://datadoghq.atlassian.net/browse/INPLAT-259
const initContainerFileNamePrefix = "c-init-time."

const latencyMetadataFileName = "inject-latency-sent"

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
	// Dir is the directory where all of the files we are looking for.
	Dir string

	// EnvVarName is what we look up to see inject time at the start of
	// scheduling.
	EnvVarName string

	// RequireExclusive is an option for whether or not we are
	// we need an exclusive lock to send latency telemetry.
	//
	// For older versions of the agent, we did not have permission
	// to write to a temporary directory,
	// but once https://github.com/DataDog/datadog-agent/pull/32828
	// is released, we will want to turn this if we have enough
	// coverage.
	RequireExclusive bool

	Logger *zap.Logger

	EnvLookupFunc     func(string) (string, bool)
	GlobFunc          func(string) ([]string, error)
	ReadFileFunc      func(string) ([]byte, error)
	FlockOpenFileFunc func(string, func(FlockStatus))
}

func (o *Options) env(name string) (string, bool) {
	lookupEnv := os.LookupEnv
	if o.EnvLookupFunc != nil {
		lookupEnv = o.EnvLookupFunc
	}

	return lookupEnv(name)
}

func (o *Options) glob(dir string) ([]string, error) {
	glob := filepath.Glob
	if o.GlobFunc != nil {
		glob = o.GlobFunc
	}

	return glob(filepath.Join(dir, initContainerFileNamePrefix+"*"))
}

func (o *Options) readFile(name string) ([]byte, error) {
	readFile := os.ReadFile
	if o.ReadFileFunc != nil {
		readFile = o.ReadFileFunc
	}

	return readFile(name)
}

func (o *Options) withExclusiveFile(name string, f func(FlockStatus)) {
	forOpenFile := withFlockStatus
	if o.FlockOpenFileFunc != nil {
		forOpenFile = o.FlockOpenFileFunc
	}

	forOpenFile(name, f)
}

// StartupTimeData fetches the data from the filesystem.
// Errors out if the data is invalid.
func GetPodStartupTimes(o Options) (*PodStartupTimes, error) {
	if !shouldCheckStartupTimes(o) {
		return nil, nil
	}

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

func shouldCheckStartupTimes(o Options) bool {
	var (
		shouldSend bool
		path       = filepath.Join(o.Dir, latencyMetadataFileName)
	)

	o.Logger.Debug("checking startup time",
		zap.String("path", path),
		zap.Bool("default", shouldSend))

	o.withExclusiveFile(path, func(f FlockStatus) {
		o.Logger.Debug("callback")
		if f.File == nil {
			// N.B. by default if there is a RO fs, we'll send metrics
			// because that is what the behavior was prior to
			// https://github.com/DataDog/datadog-agent/pull/32828
			// going out.
			o.Logger.Debug("no startup time file found, likely RO filesystem")
			shouldSend = !o.RequireExclusive
			return
		}

		// once we are in a FS where we can read a file that can
		// be written, we respect the lock and only send once
		if !f.LockAcquired {
			o.Logger.Debug("file found but locked")
			shouldSend = false
			return
		}

		buf := make([]byte, 1)
		n, err := f.File.Read(buf)
		if err != nil {
			o.Logger.Debug("error reading file for lock", zap.Error(err))
			shouldSend = false
			return
		}

		if n > 0 {
			o.Logger.Debug("file found already written, not sending")
			shouldSend = false
			return
		}

		o.Logger.Debug("writing file")
		_, err = f.File.WriteAt([]byte("1"), 0)
		if err != nil {
			o.Logger.Debug("error writing file, not sending telemetry", zap.Error(err))
			shouldSend = false
			return
		}

		shouldSend = true
	})

	return shouldSend
}

func parseTimestamp(in string) (time.Time, error) {
	t, err := strconv.ParseInt(strings.TrimSpace(in), 10, 64)
	if err != nil {
		return time.Time{}, err
	}

	return time.Unix(t, 0), nil
}

type FlockStatus struct {
	File         *os.File
	LockAcquired bool
}

// ForOpenFile opens the file given the permissions and attempts to acquire
// a non-blocking exclusive flock to it.
//
// If the callback is called with a non-nil file, you have exclusive access
// to it with a flock, this will be released once the function exits.
func withFlockStatus(path string, fn func(FlockStatus)) {
	var status FlockStatus
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		fn(status)
		return
	}
	defer file.Close()
	status.File = file

	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err == nil {
		status.LockAcquired = true
		defer syscall.Flock(int(file.Fd()), syscall.LOCK_UN) //nolint:errcheck
	}

	fn(status)
}
