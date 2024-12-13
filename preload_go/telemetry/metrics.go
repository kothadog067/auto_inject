// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache License Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2022 Datadog, Inc.

package telemetry

import (
	"time"
)

type metricKind string

var (
	metricKindCount metricKind = "count"
)

type Metric struct {
	Name string
	Val  float64
	Tags []string
}

func Inc(name string, tags ...string) Metric {
	return Metric{
		Name: name,
		Val:  1,
		Tags: tags,
	}
}

func metricsToSeries(ms []Metric, extraTags []string) []Series {
	ss := make([]Series, len(ms))
	for i, m := range ms {
		ss[i] = Series{
			Metric: m.Name,
			Type:   string(metricKindCount),
			Common: true, // are all of our metrics common?
			Points: [][2]float64{
				{float64(time.Now().Unix()), m.Val},
			},
			Tags: append(m.Tags, extraTags...),
		}
	}

	return ss
}
