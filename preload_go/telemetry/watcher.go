package telemetry

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"syscall"
	"time"

	"go.uber.org/zap"
)

type TelemetryWatcher struct {
	receiver       *LocalTelemetryReceiver
	instrTelClient *InstruTelClient
	logger         *zap.Logger
	platform       Platform
}

func NewTelemetryWatcher(clienfCfg ClientConfig, platform Platform, logger *zap.Logger) *TelemetryWatcher {
	return &TelemetryWatcher{
		receiver: &LocalTelemetryReceiver{
			reader: os.Stdin,
			logger: logger,
		},
		instrTelClient: NewClient(clienfCfg, logger),
		platform:       platform,
		logger:         logger,
	}
}

func (t *TelemetryWatcher) ForwardTelemetry(ctx context.Context, timeout time.Duration) {
	err := t.forwardTelemetry(ctx, timeout)
	if err != nil {
		t.logger.Debug("failed forwarding telemetry", zap.Error(err))
	}
}

func (t *TelemetryWatcher) WatchParentProcess(ctx context.Context, timeout time.Duration) {
	parentPid := os.Getppid()
	exitStatus, timedOut, err := waitPID(ctx, parentPid, timeout)
	if err != nil {
		t.logger.Debug("failed waiting on process", zap.Error(err))
		return
	}
	// Success case, the process started and exited correctly
	if timedOut || exitStatus == 0 {
		return
	}

	// Read telemetry data to report accurate service
	data := t.receiver.readData()
	err = t.instrTelClient.SendMetricPoint(ctx, data.info, fmt.Sprintf("%s_lib_injection.process_exit", string(t.platform)), []string{
		"exit_status:" + string(strconv.Itoa(exitStatus)),
	}, true)
	if err != nil {
		t.logger.Debug("failed send process exit telemetry", zap.Error(err))
	}
}

func (t *TelemetryWatcher) forwardTelemetry(ctx context.Context, waitForDataTimeout time.Duration) (err error) {
	waitForDataCtx, cancel := context.WithTimeout(ctx, waitForDataTimeout)
	data := t.receiver.waitForData(waitForDataCtx)
	cancel()

	status := "failure"
	if data.status != "" {
		status = data.status
	}
	return t.instrTelClient.SendProcessTelemetry(ctx, t.platform, data.info, status)
}

func waitPID(ctx context.Context, pid int, timeout time.Duration) (exitStatus int, timedOut bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	type result struct {
		exitStatus int
		err        error
	}
	done := make(chan result, 1)
	go func() {
		defer close(done)
		wstatus := syscall.WaitStatus(0)
		// TODO: This will block until the process exits, which is unfortunate, because we want to
		// wait only for a few seconds.
		// The correct way of cancelling this operation would be to set-up a SIGALRM signal on
		// this thread (need to lock the OS thread this groutine uses).
		// After the signal, this syscall would return with EINTR
		_, err = syscall.Wait4(pid, &wstatus, 0, nil)
		if err != nil {
			done <- result{0, fmt.Errorf("waiting for PID %v: %w", pid, err)}
		}
		if !wstatus.Exited() {
			done <- result{0, fmt.Errorf("Wait4 returned without error but process hasn't exited")}
		}
		done <- result{wstatus.ExitStatus(), nil}
	}()
	select {
	case <-ctx.Done():
		return 0, true, nil
	case res := <-done:
		return res.exitStatus, false, res.err
	}
}
