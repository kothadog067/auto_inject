package crashreceiver

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/metadata"
	"github.com/datadog/preload_go/telemetry"
	"github.com/datadog/preload_go/telemetry/message"
)

func HandleCrashReceiver(logger *zap.Logger, tc telemetry.Client, args []string, stdin io.Reader) error {
	if len(args) < 5 {
		return fmt.Errorf("crash receiver called with not enough arguments")
	}

	sigName := args[2]
	runtimeID := args[3]
	stage := args[4]

	parentPid := os.Getppid()

	// Convert the signal number to a signal name
	if signalNum, err := strconv.Atoi(sigName); err == nil {
		switch signalNum {
		case int(syscall.SIGSEGV):
			sigName = "SIGSEGV"
		case int(syscall.SIGABRT):
			sigName = "SIGABRT"
		case int(syscall.SIGBUS):
			sigName = "SIGBUS"
		}
	}

	var err error

	ti := telemetry.Meta{
		RuntimeID:       runtimeID,
		Language:        "unknown",
		LanguageVersion: "unknown",
		TracerVersion:   "unknown",
	}

	// 'inject.crash' metric
	tc.Incr(ti, telemetry.Inc("inject.crash", "signal:"+sigName, "stage:"+stage))

	// InjectionMetadata is used for troubleshooting
	im := metadata.NewInjectionMetadata(int32(parentPid))
	im.SetResult(
		metadata.ResultError,
		metadata.ResultClassCrash,
		"The process terminated due to signal '"+sigName+"'",
	)
	im.SetRuntimeId(runtimeID)
	tc.AddInjectionMetadata(ti, im)

	err = tc.Flush(context.Background())
	if err != nil {
		logger.Error("failed to send crash telemetry", zap.Error(err))
		return err
	}

	// Now that we flushed the simple telemetry, emit the crash report
	var stacktrace string
	addrs, err := io.ReadAll(stdin)
	if err != nil {
		tc.Incr(ti, telemetry.Inc("inject.anomaly", "reason:read_stacktrace_from_crash_collector_failed"))
		stacktrace = "[incomplete stacktrace]\n"
	}

	stacktrace += formatStacktrace(parentPid, string(addrs))

	tc.Log(ti, &message.Log{
		Message:    "Injector crash tracker caught a signal",
		Tags:       "signal:" + sigName + ",stage:" + stage,
		Level:      message.LogLevelError,
		StackTrace: stacktrace,
		TracerTime: time.Now().Unix(),
		Count:      1,
		IsCrash:    true,
	})

	err = tc.Flush(context.Background())
	if err != nil {
		logger.Error("failed to send crash report telemetry", zap.Error(err))
		return err
	}

	logger.Info("crash telemetry sent successfully")
	return nil
}

func formatStacktrace(pid int, addrs string) string {
	addressesAsString := strings.Split(addrs, ",")
	addresses := make([]uint64, len(addressesAsString))
	for i, addr := range addressesAsString {
		addresses[i], _ = strconv.ParseUint(addr, 0, 64)
	}

	symbols, err := Symbolize(pid, addresses)
	if err != nil {
		return addrs
	}

	stack := []string{}
	for _, symbol := range symbols {
		symbolName := symbol.Symbol
		if symbol.Symbol == "" {
			symbolName = "??"
		}

		var line string
		if symbol.File != "" {
			line = fmt.Sprintf("%s [%s +0x%x]", symbolName, symbol.File, symbol.FileOffset)
		} else {
			line = fmt.Sprintf("%s [??]", symbolName)
		}

		stack = append(stack, line)
	}
	return strings.Join(stack, "\n")
}
