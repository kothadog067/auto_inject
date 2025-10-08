package crashreceiver

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"syscall"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/metadata"
	"github.com/datadog/preload_go/telemetry"
)

func HandleCrashReceiver(logger *zap.Logger, tc telemetry.Client, args []string) error {
	if len(args) < 5 {
		return fmt.Errorf("crash receiver called with not enough arguments")
	}

	sigName := args[2]
	runtimeID := args[3]
	stage := args[4]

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

	ti := telemetry.Meta{
		RuntimeID: runtimeID,
	}

	// 'inject.crash' metric
	tc.Incr(ti, telemetry.Inc("inject.crash", "signal:"+sigName, "stage:"+stage))

	// InjectionMetadata is used for troubleshooting
	im := metadata.NewInjectionMetadata(int32(os.Getppid()))
	im.SetResult(
		metadata.ResultError,
		metadata.ResultClassCrash,
		"The process terminated due to signal '"+sigName+"'",
	)
	tc.AddInjectionMetadata(ti, im)

	err := tc.Flush(context.Background())
	if err != nil {
		logger.Error("failed to send crash telemetry", zap.Error(err))
		return err
	}

	logger.Info("crash telemetry sent successfully")
	return nil
}
