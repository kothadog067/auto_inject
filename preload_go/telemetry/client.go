// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache License Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2022 Datadog, Inc.

// Package telemetry implements a client for sending telemetry information to
// Datadog regarding usage of an APM library such as tracing or profiling.
package telemetry

import (
	"context"
	"os"
	"runtime"
	"sync/atomic"
	"time"

	"go.uber.org/zap"

	"github.com/google/uuid"

	"github.com/datadog/preload_go/telemetry/internal"
	"github.com/datadog/preload_go/telemetry/internal/osinfo"
	"github.com/datadog/preload_go/telemetry/message"
	"github.com/datadog/preload_go/telemetry/series"
)

type Series = message.Series

type ClientConfig struct {
	URL                  string
	UnixDomainSocketPath string
}

type Client interface {
	Incr(ti Meta, series ...Series)
	Flush(ctx context.Context) error
	AddDefaultMetricTags([]string)
}

type ClientOption func(Client)

func WithDefaultTags(tags []string) ClientOption {
	return func(c Client) {
		c.AddDefaultMetricTags(tags)
	}
}

func NewClient(config ClientConfig, logger *zap.Logger, opts ...ClientOption) Client {
	cl := &bufferedClient{
		seqID:     0,
		submitter: newHTTPSubmitter(config, logger),
	}

	for _, opt := range opts {
		opt(cl)
	}

	return cl
}

const unknownValue string = "unknown"

type bufferedClient struct {
	submitter Submitter
	seqID     int64
	reqs      []*message.Request

	defaultMetricTags []string
}

func (c *bufferedClient) Incr(ti Meta, series ...Series) {
	c.reqs = append(c.reqs, c.newMetricsRequest(
		ti.Normalized(unknownValue),
		series,
	))
}

func (c *bufferedClient) AddDefaultMetricTags(tags []string) {
	c.defaultMetricTags = append(c.defaultMetricTags, tags...)
}

func (c *bufferedClient) Flush(ctx context.Context) error {
	// TODO: batch if possible
	reqs := c.reqs
	c.reqs = nil
	for _, r := range reqs {
		if err := c.submitter.Submit(ctx, r); err != nil {
			return err
		}
	}
	return nil
}

// newMetricsRequests constructs a telemetry request with a Series payload.
func (c *bufferedClient) newMetricsRequest(ti Meta, ss []Series) *message.Request {
	return c.newRequest(ti, &message.Metrics{
		Namespace:   "tracers",
		LibLanguage: ti.Ti.Language,
		LibVersion:  ti.Ti.TracerVersion,
		Series:      c.withDefaultTags(ss),
	})
}

func (c *bufferedClient) withDefaultTags(ss []Series) []Series {
	tagsFn := series.WithTags(c.defaultMetricTags...)
	for i, s := range ss {
		tagsFn(&s)
		ss[i] = s
	}

	return ss
}

// newRequests populates a request with the common fields shared by all requests
// sent through this BufferedTelemetryClient
func (c *bufferedClient) newRequest(ti Meta, payload any) *message.Request {
	seqID := atomic.AddInt64(&c.seqID, 1)
	hostname, _ := os.Hostname()
	return &message.Request{
		APIVersion:  "v1",
		RequestType: message.RequestTypeGenerateMetrics,
		TracerTime:  time.Now().Unix(),
		RuntimeID:   uuid.New().String(),
		SeqID:       seqID,
		Application: message.Application{
			ServiceName:     ti.Si.Service,
			Env:             ti.Si.Env,
			ServiceVersion:  ti.Si.Version,
			TracerVersion:   ti.Ti.TracerVersion,
			LanguageName:    ti.Ti.Language,
			LanguageVersion: ti.Ti.LanguageVersion,
		},
		Host: message.Host{
			Hostname:     hostname,
			ContainerID:  internal.ContainerID(),
			OS:           osinfo.OSName(),
			OSVersion:    osinfo.OSVersion(),
			Architecture: runtime.GOARCH,
		},
		Payload: payload,
	}
}

type Meta struct {
	Si ServiceMeta
	Ti TracerMeta
}

func (m Meta) Normalized(unknown string) Meta {
	if m.Ti.Language == "" {
		m.Ti.Language = unknown
	}
	if m.Ti.TracerVersion == "" {
		m.Ti.TracerVersion = unknown
	}
	if m.Ti.LanguageVersion == "" {
		m.Ti.LanguageVersion = unknown
	}
	if m.Si.Service == "" {
		m.Si.Service = unknown
	}
	if m.Si.Env == "" {
		m.Si.Env = unknown
	}

	return m
}

type ServiceMeta struct {
	Service string
	Env     string
	Version string
}

type TracerMeta struct {
	Language        string
	TracerVersion   string
	LanguageVersion string
}

func Inc(name string, tags ...string) Series {
	return series.New(name, series.WithCount(), series.WithTags(tags...))
}
