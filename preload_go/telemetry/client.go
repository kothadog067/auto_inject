// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache License Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2022 Datadog, Inc.

// Package telemetry implements a client for sending telemetry information to
// Datadog regarding usage of an APM library such as tracing or profiling.
package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime"
	"sync/atomic"
	"time"

	"go.uber.org/zap"

	"github.com/google/uuid"

	"github.com/datadog/preload_go/telemetry/internal"
	"github.com/datadog/preload_go/telemetry/internal/osinfo"
)

type InstruTelClient struct {
	Submitter Submitter
	SeqID     int64
	Logger    *zap.Logger
}

type ClientConfig struct {
	URL                  string
	UnixDomainSocketPath string
}

const DefaultURL = "http://localhost/telemetry/proxy/api/v2/apmtelemetry"

func NewClient(config ClientConfig, logger *zap.Logger) *InstruTelClient {
	return &InstruTelClient{
		SeqID: 0,
		Submitter: &InstruTelSubmitter{
			URL: config.URL,
			Client: &http.Client{
				// We copy the transport to avoid using the default one, as it might be
				// augmented with tracing, and we don't want these calls to be recorded.
				// See https://golang.org/pkg/net/http/#DefaultTransport .
				Transport: &http.Transport{
					Proxy: http.ProxyFromEnvironment,
					DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
						d := &net.Dialer{
							Timeout:   30 * time.Second,
							KeepAlive: 30 * time.Second,
						}
						return d.DialContext(ctx, "unix", config.UnixDomainSocketPath)
					},
					MaxIdleConns:          100,
					IdleConnTimeout:       90 * time.Second,
					TLSHandshakeTimeout:   10 * time.Second,
					ExpectContinueTimeout: 1 * time.Second,
				},
				Timeout: 5 * time.Second,
			},
			Logger: logger,
		},
		Logger: logger,
	}
}

type metricKind string

var (
	metricKindCount metricKind = "count"
)

type metric struct {
	name  string
	kind  metricKind
	value float64
	// Unix timestamp
	ts     float64
	tags   []string
	common bool
}

// makeMetric adds the value to a count with the given name and tags. If the metric
// is not language-specific, common should be set to true
func makeMetric(name string, value float64, tags []string, common bool) metric {
	m := metric{
		name:   name,
		kind:   metricKindCount,
		tags:   append([]string(nil), tags...),
		common: common,
		value:  value,
		ts:     float64(time.Now().Unix()),
	}
	return m
}

// buildMetricRequest sends any outstanding telemetry messages and aggregated metrics to be
// sent to the backend. Requests are sent in the background. Should be called
// with c.mu locked
func (c *InstruTelClient) buildMetricRequest(m metric, info TelemetryInfo) *Request {
	r := c.newRequest(info)
	payload := &Metrics{
		Namespace:   "tracers",
		LibLanguage: mapLanguage(info.Ti.Language),
		LibVersion:  info.Ti.TracerVersion,
	}
	s := Series{
		Metric: m.name,
		Type:   string(m.kind),
		Tags:   m.tags,
		Common: m.common,
	}
	s.Points = [][2]float64{{m.ts, m.value}}
	payload.Series = append(payload.Series, s)
	r.Payload = payload
	return r
}

func (c *InstruTelClient) SendMetricPoint(ctx context.Context, info TelemetryInfo, metricName string, tags []string, common bool) error {
	m := makeMetric(metricName, 1, tags, common)
	c.Logger.Debug("submitting telemetry metric",
		zap.String("name", m.name), zap.Float64("value", m.value), zap.Strings("tags", m.tags),
	)
	r := c.buildMetricRequest(m, info)
	err := c.Submitter.Submit(ctx, r)
	if err != nil {
		return err
	}
	return nil
}

func (c *InstruTelClient) SendProcessTelemetry(ctx context.Context, platform Platform, info TelemetryInfo, status string) error {
	return c.SendMetricPoint(ctx, info, fmt.Sprintf("%s_lib_injection.%s", platform, status), nil, true)
}

type InstruTelSubmitter struct {
	URL    string
	Client *http.Client
	Logger *zap.Logger
}

// submit posts a telemetry request to the backend. This is for internal DD metric tracking
func (c *InstruTelSubmitter) Submit(ctx context.Context, r *Request) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}

	c.Logger.Debug("request json", zap.String("request", string(b)))

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header = http.Header{
		"Content-Type":              {"application/json"},
		"DD-Telemetry-API-Version":  {"v1"},
		"DD-Telemetry-Request-Type": {string(r.RequestType)},
	}
	req.ContentLength = int64(len(b))

	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		return errBadStatus(resp.StatusCode)
	}
	return nil
}

// newRequests populates a request with the common fields shared by all requests
// sent through this Client
func (c *InstruTelClient) newRequest(info TelemetryInfo) *Request {
	seqID := atomic.AddInt64(&c.SeqID, 1)
	hostname, _ := os.Hostname()
	return &Request{
		APIVersion:  "v1",
		RequestType: RequestTypeGenerateMetrics,
		TracerTime:  time.Now().Unix(),
		RuntimeID:   uuid.New().String(),
		SeqID:       seqID,
		Application: Application{
			ServiceName:     info.Si.Service,
			Env:             info.Si.Env,
			ServiceVersion:  info.Si.Version,
			TracerVersion:   info.Ti.TracerVersion,
			LanguageName:    mapLanguage(info.Ti.Language),
			LanguageVersion: info.Ti.LanguageVersion,
		},
		Host: Host{
			Hostname:     hostname,
			ContainerID:  internal.ContainerID(),
			OS:           osinfo.OSName(),
			OSVersion:    osinfo.OSVersion(),
			Architecture: runtime.GOARCH,
		},
	}
}

type errBadStatus int

func (e errBadStatus) Error() string { return fmt.Sprintf("bad HTTP response status %d", e) }

type Submitter interface {
	Submit(ctx context.Context, r *Request) error
}

var langMap = map[string]string{
	"java":          "jvm",
	"buildpackjava": "jvm",
	"mvn":           "jvm",
	"node":          "nodejs",
	"nodemon":       "nodejs",
	"python":        "python",
	"python3":       "python",
	"python3.11":    "python",
	"python3.10":    "python",
	"python3.9":     "python",
	"python3.8":     "python",
	"python3.7":     "python",
	"pythonscript":  "python",
	"dotnet":        "dotnet",
	"dotnetbinary":  "dotnet",
	"ruby":          "ruby",
	"bundle":        "ruby",
	"rubyscript":    "ruby",
	// not supported yet, should never be used, but include anyway
	"go":  "go",
	"php": "php",
	"cpp": "cpp",
}

func mapLanguage(in string) string {
	out, ok := langMap[in]
	if !ok {
		return in
	}
	return out
}
