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
	SetInjectionMetadata(ti Meta, meta *InjectionMetadata)
}

type ClientOption func(Client)

func WithDefaultTags(tags []string) ClientOption {
	return func(c Client) {
		c.AddDefaultMetricTags(tags)
	}
}

func NewBufferedClient(config ClientConfig, logger *zap.Logger, opts ...ClientOption) *bufferedClient {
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
	metaSet   bool

	defaultMetricTags []string
}

func (c *bufferedClient) Incr(ti Meta, series ...Series) {
	c.reqs = append(c.reqs, c.newMetricsRequest(
		ti.Normalized(unknownValue),
		series,
	))
}

func (c *bufferedClient) SetInjectionMetadata(ti Meta, meta *InjectionMetadata) {
	if c.metaSet {
		return
	}

	c.reqs = append(c.reqs, c.newRequest(
		message.RequestTypeInjectionMetadata,
		ti,
		meta,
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
	return c.newRequest(message.RequestTypeGenerateMetrics, ti, &message.Metrics{
		Namespace:   "tracers",
		LibLanguage: ti.Language,
		LibVersion:  ti.TracerVersion,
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
func (c *bufferedClient) newRequest(requestType message.RequestType, ti Meta, payload any) *message.Request {
	seqID := atomic.AddInt64(&c.seqID, 1)
	hostname, _ := os.Hostname()
	return &message.Request{
		APIVersion:  "v1",
		RequestType: requestType,
		TracerTime:  time.Now().Unix(),
		RuntimeID:   uuid.New().String(),
		SeqID:       seqID,
		Application: message.Application{
			ServiceName:     unknownValue, // The service name must be set to be valid, but is set to unknown due to PII.
			Env:             unknownValue, // The env must be set to be valid, but is set to unknown due to PII.
			TracerVersion:   ti.TracerVersion,
			LanguageName:    ti.Language,
			LanguageVersion: ti.LanguageVersion,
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

type noopClient struct{}

func NewNoopClient() *noopClient {
	return &noopClient{}
}

func (c *noopClient) Incr(ti Meta, series ...Series) {}

func (c *noopClient) AddDefaultMetricTags(tags []string) {}

func (c *noopClient) Flush(ctx context.Context) error {
	return nil
}

func (c *noopClient) SetInjectionMetadata(ti Meta, meta *InjectionMetadata) {}

type Meta struct {
	Language        string
	TracerVersion   string
	LanguageVersion string
}

func (m Meta) Normalized(unknown string) Meta {
	if m.Language == "" {
		m.Language = unknown
	}
	if m.TracerVersion == "" {
		m.TracerVersion = unknown
	}
	if m.LanguageVersion == "" {
		m.LanguageVersion = unknown
	}

	return m
}

func Inc(name string, tags ...string) Series {
	return series.New(name, series.WithCount(), series.WithTags(tags...))
}
