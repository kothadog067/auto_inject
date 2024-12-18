// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache License Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2022 Datadog, Inc.

package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/telemetry/message"
)

type Submitter interface {
	Submit(ctx context.Context, r *message.Request) error
}

type errBadStatus int

func (e errBadStatus) Error() string {
	return fmt.Sprintf("bad HTTP response status %d", e)
}

func newHTTPSubmitter(config ClientConfig, logger *zap.Logger) *httpSubmitter {
	return &httpSubmitter{
		Logger: logger,
		URL:    config.URL,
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
	}
}

type httpSubmitter struct {
	URL    string
	Client *http.Client
	Logger *zap.Logger
}

func (c *httpSubmitter) Submit(ctx context.Context, r *message.Request) error {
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
