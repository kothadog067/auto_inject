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

type Client struct {
	// URL for the Datadog agent telemetry endpoint
	URL    string
	Client *http.Client
	Logger *zap.Logger
}

type ClientConfig struct {
	URL                  string
	UnixDomainSocketPath string
}

// URL path is "telemetry/proxy/api/v2/apmtelemetry"

func NewClient(config ClientConfig, logger *zap.Logger) *Client {
	return &Client{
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
func (ms *MetricSender) buildMetricRequest(m metric, si ServiceInfo, ti TracerInfo) *Request {
	r := ms.newRequest(si, ti)
	payload := &Metrics{
		Namespace:   "tracers",
		LibLanguage: mapLanguage(ti.Language),
		LibVersion:  ti.TracerVersion,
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

type ServiceInfo struct {
	Service string
	Env     string
	Version string
}

type TracerInfo struct {
	Language        string
	TracerVersion   string
	LanguageVersion string
}

// newRequests populates a request with the common fields shared by all requests
// sent through this Client
func (ms *MetricSender) newRequest(si ServiceInfo, ti TracerInfo) *Request {
	seqID := atomic.AddInt64(&ms.seqID, 1)
	hostname, _ := os.Hostname()
	return &Request{
		APIVersion:  "v1",
		RequestType: RequestTypeGenerateMetrics,
		TracerTime:  time.Now().Unix(),
		RuntimeID:   uuid.New().String(),
		SeqID:       seqID,
		Application: Application{
			ServiceName:     si.Service,
			Env:             si.Env,
			ServiceVersion:  si.Version,
			TracerVersion:   ti.TracerVersion,
			LanguageName:    mapLanguage(ti.Language),
			LanguageVersion: ti.LanguageVersion,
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

// submit posts a telemetry request to the backend. This is for internal DD metric tracking
func (c *Client) Submit(ctx context.Context, r *Request) error {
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

type errBadStatus int

func (e errBadStatus) Error() string { return fmt.Sprintf("bad HTTP response status %d", e) }

/*
https://github.com/DataDog/instrumentation-telemetry-api-docs/blob/main/GeneratedDocumentation/ApiDocs/v1/producing-telemetry.md#generate-metrics
*/

type StatClient interface {
	Count(name string, value int64, tags []string, rate float64) error
	Incr(name string, tags []string, amt float64) error
	Close() error
}

type Submitter interface {
	Submit(ctx context.Context, r *Request) error
}

type MetricSender struct {
	Client      Submitter
	seqID       int64
	StatsClient StatClient
}

// Success is called to report that a tracer injection was successful.
func (ms *MetricSender) Success(ctx context.Context, platform Platform, si ServiceInfo, ti TracerInfo) error {
	return ms.doSend(ctx, platform, si, ti, "success")
}

// Standard tags for library entrypoint metrics
type RuntimeMetadata struct {
	LanguageName    string
	LanguageVersion string
	RuntimeName     string
	RuntimeVersion  string
	TracerName      string
	TracerVersion   string
}

func (ms *MetricSender) Incr(name string, mt RuntimeMetadata, t []string) error {
	tags := []string{
		fmt.Sprintf("language:%s", mt.LanguageName),
		fmt.Sprintf("version:%s", mt.LanguageVersion),
		fmt.Sprintf("runtime:%s", mt.RuntimeName),
		fmt.Sprintf("runtime_version:%s", mt.RuntimeVersion),
		fmt.Sprintf("tracer:%s", mt.TracerName),
		fmt.Sprintf("tracer_version:%s", mt.TracerVersion),
	}
	tags = append(tags, t...)
	m := makeMetric(
		fmt.Sprintf(name),
		1,
		tags,
		true)

	si := ServiceInfo{
		Service: os.Getenv("DD_SERVICE"),
		Env:     os.Getenv("DD_ENV"),
		Version: os.Getenv("DD_VERSION"),
	}
	ti := TracerInfo{
		Language:        mt.LanguageName,
		TracerVersion:   mt.TracerVersion,
		LanguageVersion: mt.LanguageVersion,
	}
	r := ms.buildMetricRequest(m, si, ti)
	err := ms.Client.Submit(context.Background(), r)
	if err != nil {
		return err
	}
	return err
}

func (ms *MetricSender) doSend(ctx context.Context, platform Platform, si ServiceInfo, ti TracerInfo, status string) error {
	m := makeMetric(
		fmt.Sprintf("%s_lib_injection.%s", platform, status),
		1,
		nil,
		true)
	r := ms.buildMetricRequest(m, si, ti)
	err := ms.Client.Submit(ctx, r)
	if err != nil {
		return err
	}
	// send user-visible information about lib injection via the agent
	err = ms.StatsClient.Count(fmt.Sprintf("datadog.apm.%s_lib_injection.%s", platform, status),
		1,
		[]string{
			fmt.Sprintf("language:%s", mapLanguage(ti.Language)),
			fmt.Sprintf("version:%s", ti.TracerVersion)},
		1)
	if err != nil {
		return err
	}
	return ms.StatsClient.Close()
}

// Failure is called to report that a tracer injection was unsuccessful.
func (ms *MetricSender) Failure(ctx context.Context, platform Platform, si ServiceInfo, ti TracerInfo) error {
	return ms.doSend(ctx, platform, si, ti, "failure")
}

type Platform string

const (
	Direct Platform = "host"
	Docker Platform = "docker"
	K8S    Platform = "k8s"
)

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
