package k8s

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/datadog/preload_go/telemetry"
)

func TestParseTimestamp(t *testing.T) {
	dd := []string{
		"1733514974",
		"1733514975",
	}
	for _, d := range dd {
		in := d
		t.Run(d, func(t *testing.T) {
			out, err := parseTimestamp(in)
			require.NoError(t, err)
			require.Equal(t, in, fmt.Sprintf("%d", out.Unix()))
		})
	}
}

func TestGetPodStartTimes(t *testing.T) {
	var (
		now        = time.Now()
		injectTime = now.Add(-1 * time.Minute)
	)

	dd := []struct {
		name       string
		containers []ContainerEndTime
		expected   []tseries
	}{
		{
			name: "one init container",
			containers: []ContainerEndTime{
				{
					Name: "inject",
					Time: injectTime.Add(time.Second),
				},
			},
			expected: []tseries{
				{
					Name:     "inject.latency.init_container",
					Tags:     []string{"container_name:inject"},
					Duration: time.Second,
				},
				{
					Name:     "inject.latency.end_to_end",
					Tags:     []string{"num_init_containers:1"},
					Duration: time.Minute,
				},
				{
					Name:     "inject.latency.baseline",
					Tags:     []string{"num_init_containers:1"},
					Duration: time.Minute - time.Second,
				},
			},
		},
		{
			name: "two containers",
			containers: []ContainerEndTime{
				{
					Name: "inject",
					Time: injectTime.Add(time.Second),
				},
				{
					Name: "second",
					Time: injectTime.Add(2 * time.Second),
				},
			},
			expected: []tseries{
				{
					Name:     "inject.latency.init_container",
					Tags:     []string{"container_name:inject"},
					Duration: time.Second,
				},
				{
					Name:     "inject.latency.init_container",
					Tags:     []string{"container_name:second"},
					Duration: time.Second,
				},
				{
					Name:     "inject.latency.end_to_end",
					Tags:     []string{"num_init_containers:2"},
					Duration: time.Minute,
				},
				{
					Name:     "inject.latency.baseline",
					Tags:     []string{"num_init_containers:2"},
					Duration: time.Minute - 2*time.Second,
				},
			},
		},
	}

	for _, d := range dd {
		t.Run(d.name, func(t *testing.T) {
			times := PodStartupTimes{
				InjectStartTime:   injectTime,
				ContainerEndTimes: d.containers,
			}
			requireSeriesDistribution(t, d.expected, times.Series(now))
		})
	}
}

type tseries struct {
	Name     string
	Tags     []string
	Duration time.Duration
}

func requireSeriesDistribution(t *testing.T, expected []tseries, actual []telemetry.Series) {
	t.Helper()

	expectedSeries := make([]telemetry.Series, len(expected))
	for i, s := range expected {
		expectedSeries[i] = telemetry.Series{
			Metric: s.Name,
			Type:   "distribution",
			Tags:   s.Tags,
			Common: true,
			Points: [][2]float64{{0, float64(s.Duration.Milliseconds())}},
		}
	}

	requireSeries(t, expectedSeries, actual)
}

func requireSeries(t *testing.T, expected, actual []telemetry.Series) {
	t.Helper()
	require.Equal(t, len(expected), len(actual))

	for i, x := range expected {
		require.Equal(t, x.Metric, actual[i].Metric, "expected metric name to be %s", x.Metric)
		require.Equal(t, x.Type, actual[i].Type, "expected series type to be %s", x.Type)
		require.Equal(t, x.Tags, actual[i].Tags, "expected series tags to be %v", x.Tags)
		require.Equal(t, x.Points[0][1], actual[i].Points[0][1], "expected value to be %v", x.Points[0][1])
	}
}
