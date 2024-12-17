// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache License Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2022 Datadog, Inc.

package telemetry

import (
	"time"
)

const (
	metricKindCount        = "count"
	metricKindDistribution = "distribution"
)

type ConfigureMetric func(s *Series)

func Duration(val time.Duration) ConfigureMetric {
	return func(s *Series) {
		s.Type = string(metricKindDistribution)
		s.Points = [][2]float64{{
			now(), float64(val.Milliseconds()),
		}}
	}
}

func Incr() ConfigureMetric {
	return func(s *Series) {
		s.Type = metricKindCount
		s.Points = [][2]float64{{now(), 1}}
	}
}

func Tags(tags ...string) ConfigureMetric {
	return func(s *Series) {
		s.Tags = append(s.Tags, tags...)
	}
}

func M(name string, opts ...ConfigureMetric) Series {
	s := Series{
		Metric: name,
		Type:   metricKindCount,
		Common: true,
	}

	for _, c := range opts {
		c(&s)
	}

	return s
}

func Inc(name string, tags ...string) Series {
	return M(name, Incr(), Tags(tags...))
}

func now() float64 {
	return float64(time.Now().Unix())
}
