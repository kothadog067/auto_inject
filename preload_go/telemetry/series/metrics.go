// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache License Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2022 Datadog, Inc.

package series

import (
	"time"

	"github.com/datadog/preload_go/telemetry/message"
)

type Series = message.Series

func New(name string, opts ...Configure) Series {
	s := message.Series{
		Metric: name,
		Type:   metricKindCount,
		Common: true,
	}

	for _, c := range opts {
		c(&s)
	}

	return s
}

type Configure func(s *Series)

const (
	metricKindCount        = "count"
	metricKindDistribution = "distribution"
)

func WithDuration(val time.Duration) Configure {
	return func(s *Series) {
		s.Type = string(metricKindDistribution)
		s.Points = [][2]float64{{
			now(), float64(val.Milliseconds()),
		}}
	}
}

func WithCount() Configure {
	return func(s *Series) {
		s.Type = metricKindCount
		s.Points = [][2]float64{{now(), 1}}
	}
}

func WithTags(tags ...string) Configure {
	return func(s *Series) {
		s.Tags = append(s.Tags, tags...)
	}
}

func now() float64 {
	return float64(time.Now().Unix())
}
