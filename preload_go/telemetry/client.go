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

type ClientConfig struct {
	URL                  string
	UnixDomainSocketPath string
}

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

type Client interface {
	Incr(ti TelemetryInfo, metrics ...Metric)
	Flush(ctx context.Context) error
}

type BufferedTelemetryClient struct {
	submitter Submitter
	seqID     int64
	reqs      []*Request
}

func (c *BufferedTelemetryClient) Incr(ti TelemetryInfo, metrics ...Metric) {
	c.reqs = append(c.reqs, c.newMetricsRequest(ti, metrics))
}

func (c *BufferedTelemetryClient) Flush(ctx context.Context) error {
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

func NewClient(config ClientConfig, logger *zap.Logger) *BufferedTelemetryClient {
	return &BufferedTelemetryClient{
		seqID: 0,
		submitter: &InstruTelSubmitter{
			URL: config.URL,
			Client: &http.Client{
				// We copy the transport to avoid using the default one, as it might be
				// augmented with tracing, and we don't want these calls to be recorded.
				// See https://golang.org/pkg/net/http/#DefaultTransport .
				Transport: &http.Transport{
					Proxy: http.ProxyFromEnvironment,
					DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
						d := &net.Dialer{
							Timeout:   30 * time.Second,
							KeepAlive: 30 * time.Second,
						}

						// if socket path is set and the file exists we use that.
						if config.UnixDomainSocketPath != "" {
							if _, err := os.Stat(config.UnixDomainSocketPath); err == nil {
								return d.DialContext(ctx, "unix", config.UnixDomainSocketPath)
							}
						}

						return d.DialContext(ctx, network, address)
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
	}
}

type metricKind string

var (
	metricKindCount metricKind = "count"
)

func metricsToSeries(ms []Metric) []Series {
	ss := make([]Series, len(ms))
	for i, m := range ms {
		ss[i] = Series{
			Metric: m.Name,
			Type:   string(metricKindCount),
			Common: true, // are all of our metrics common?
			Points: [][2]float64{{float64(time.Now().Unix()), m.Val}},
			Tags:   append([]string(nil), m.Tags...),
		}
	}

	return ss
}

// newMetricsRequests constructs a telemetry request with a Metrics payload.
func (c *BufferedTelemetryClient) newMetricsRequest(ti TelemetryInfo, ms []Metric) *Request {
	return c.newRequest(ti, &Metrics{
		Namespace:   "tracers",
		LibLanguage: ti.Ti.Language,
		LibVersion:  ti.Ti.TracerVersion,
		Series:      metricsToSeries(ms),
	})
}

// newRequests populates a request with the common fields shared by all requests
// sent through this BufferedTelemetryClient
func (c *BufferedTelemetryClient) newRequest(ti TelemetryInfo, payload any) *Request {
	seqID := atomic.AddInt64(&c.seqID, 1)
	hostname, _ := os.Hostname()
	return &Request{
		APIVersion:  "v1",
		RequestType: RequestTypeGenerateMetrics,
		TracerTime:  time.Now().Unix(),
		RuntimeID:   uuid.New().String(),
		SeqID:       seqID,
		Application: Application{
			ServiceName:     ti.Si.Service,
			Env:             ti.Si.Env,
			ServiceVersion:  ti.Si.Version,
			TracerVersion:   ti.Ti.TracerVersion,
			LanguageName:    ti.Ti.Language,
			LanguageVersion: ti.Ti.LanguageVersion,
		},
		Host: Host{
			Hostname:     hostname,
			ContainerID:  internal.ContainerID(),
			OS:           osinfo.OSName(),
			OSVersion:    osinfo.OSVersion(),
			Architecture: runtime.GOARCH,
		},
		Payload: payload,
	}
}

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

type errBadStatus int

func (e errBadStatus) Error() string { return fmt.Sprintf("bad HTTP response status %d", e) }

type Submitter interface {
	Submit(ctx context.Context, r *Request) error
}

type InstruTelSubmitter struct {
	URL    string
	Client *http.Client
	Logger *zap.Logger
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

type TelemetryInfo struct {
	Si ServiceInfo
	Ti TracerInfo
}
