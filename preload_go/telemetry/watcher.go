package telemetry

import (
	"context"
	"fmt"
	"os"
	"time"

	"go.uber.org/zap"
)

type TelemetryWatcher struct {
	Receiver       *LocalTelemetryReceiver
	InstrTelClient *InstruTelClient
	Logger         *zap.Logger
	Platform       Platform
}

func NewTelemetryWatcher(clienfCfg ClientConfig, platform Platform, logger *zap.Logger) *TelemetryWatcher {
	return &TelemetryWatcher{
		Receiver: &LocalTelemetryReceiver{
			Reader: os.Stdin,
			Logger: logger,
		},
		InstrTelClient: NewClient(clienfCfg, logger),
		Platform:       platform,
		Logger:         logger,
	}
}

func (t *TelemetryWatcher) ForwardTelemetry(ctx context.Context, timeout time.Duration) {
	err := t.forwardTelemetry(ctx, timeout)
	if err != nil {
		t.Logger.Debug("failed forwarding telemetry", zap.Error(err))
	}
}

func (t *TelemetryWatcher) forwardTelemetry(ctx context.Context, waitForDataTimeout time.Duration) (err error) {
	waitForDataCtx, cancel := context.WithTimeout(ctx, waitForDataTimeout)
	data := t.Receiver.waitForData(waitForDataCtx)
	cancel()

	if data.ignored || (data.info.Ti.Language == UnknownValue && data.status == "success") {
		return nil
	}

	status := "failure"
	if data.status != "" {
		status = data.status
	}

	return t.InstrTelClient.SendProcessTelemetry(ctx, t.Platform, data.info, status)
}
