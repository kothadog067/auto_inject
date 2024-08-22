package preload_go

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/security"
	"github.com/datadog/preload_go/trace"
)

const (
	// https://github.com/tklauser/go-sysconf/blob/main/sysconf_linux.go#L18-L25
	_SYSTEM_CLK_TCK = 100
)

type ProcInfo struct {
	CommandLine       []string
	FileName          string
	Pid               int
	Ppid              int
	FilePath          string
	CommandWorkingDir string
	StartTimeNs       int64
	DurationNs        int64
	SystemTimeNs      int64
	UserTimeNs        int64
}

func parseNullSeparatedList(data []byte) []string {
	parts := bytes.Split(data, []byte{0})
	var result []string
	for _, part := range parts {
		result = append(result, string(part))
	}
	return result
}

func getStats(pid int) ([]string, error) {
	bytes, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return nil, err
	}
	return strings.Split(string(bytes), " "), nil
}

func getBootTime() (int64, error) {
	btimeFile := "/proc/stat"
	data, err := os.ReadFile(btimeFile)
	if err != nil {
		return 0, err
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "btime") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				return 0, fmt.Errorf("invalid btime format")
			}
			btime, err := strconv.ParseInt(fields[1], 10, 64)
			if err != nil {
				return 0, err
			}

			return btime, nil
		}
	}

	return 0, fmt.Errorf("btime not found")
}

func getProcInfos(pid int) (procInfo ProcInfo, err error) {
	// TODO wrap errors
	procInfo.Pid = pid
	var rawCmdLine []byte
	rawCmdLine, err = os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil {
		return
	}
	procInfo.CommandLine = parseNullSeparatedList(rawCmdLine)
	var stats []string
	stats, err = getStats(pid)
	if err != nil {
		return
	}
	procInfo.Ppid, err = strconv.Atoi(stats[3])
	if err != nil {
		return
	}

	procInfo.FileName = stats[1]
	// Strip parentheses around the filename
	if len(procInfo.FileName) > 2 {
		procInfo.FileName = procInfo.FileName[1 : len(procInfo.FileName)-1]
	}

	procInfo.FilePath, err = filepath.EvalSymlinks(fmt.Sprintf("/proc/%d/exe", pid))
	if err != nil {
		return
	}

	procInfo.CommandWorkingDir, err = filepath.EvalSymlinks(fmt.Sprintf("/proc/%d/cwd", pid))
	if err != nil {
		return
	}

	// TODO on kernels <= 2.6, the start time is in jiffies
	startTime, err := strconv.ParseInt(stats[21], 10, 64)
	if err != nil {
		return
	}
	btime, err := getBootTime()
	if err != nil {
		return
	}
	procInfo.StartTimeNs = (startTime * 1e9 / _SYSTEM_CLK_TCK) + btime*1e9
	procInfo.DurationNs = time.Now().UnixNano() - procInfo.StartTimeNs
	utime, err := strconv.ParseInt(stats[13], 10, 64)
	if err != nil {
		return
	}
	procInfo.UserTimeNs = int64(utime * 1e9 / _SYSTEM_CLK_TCK)
	stime, err := strconv.ParseInt(stats[14], 10, 64)
	if err != nil {
		return
	}
	procInfo.SystemTimeNs = int64(stime * 1e9 / _SYSTEM_CLK_TCK)
	return
}

func getUint64FromEnv(varName string) (uint64, error) {
	id := os.Getenv(varName)
	if id == "" {
		return 0, fmt.Errorf("missing %s", varName)
	}
	return strconv.ParseUint(id, 10, 64)
}

func TraceCmd(args []string, logger *zap.Logger) error {
	logger.Debug("env", zap.Any("env", security.FilterEnvs(os.Environ())))
	traceId, err := getUint64FromEnv("DD_TRACE_ID")
	if err != nil {
		return err
	}
	parentId, err := getUint64FromEnv("DD_PARENT_PID")
	if err != nil {
		return err
	}

	procInfo, err := getProcInfos(os.Getppid())
	if err != nil {
		return err
	}

	span := trace.Span{
		TraceID:  traceId,
		ParentID: parentId,
		SpanID:   uint64(procInfo.Pid),
		Service:  procInfo.FileName,
		Name:     procInfo.FileName,
		Resource: procInfo.FileName,
		Start:    procInfo.StartTimeNs,
		Duration: procInfo.DurationNs,
		Type:     "custom",
		Metrics: map[string]float64{
			"_dd.top_level": 1,
			"cpu.system_ms": float64(procInfo.SystemTimeNs) / 1e6,
			"cpu.user_ms":   float64(procInfo.UserTimeNs) / 1e6,
		},
		Meta: map[string]string{
			"file_path":           procInfo.FilePath,
			"command_working_dir": procInfo.CommandWorkingDir,
			"command_line":        strings.Join(procInfo.CommandLine, " "),
		},
	}

	logger.Debug("span", zap.Any("span", span))
	traceBytes, err := json.Marshal(trace.Traces{trace.Trace{&span}})
	if err != nil {
		return err
	}

	agentURL := agentURLFromEnv(logger)

	switch agentURL.Scheme {
	case "unix":
		return sendToUnixSocket(agentURL.Path, traceBytes)
	default:
		resp, err := http.Post(agentURL.String()+"/v0.4/traces", "application/json", bytes.NewReader(traceBytes))
		if err != nil {
			return err
		}
		defer resp.Body.Close()
	}
	return nil
}

func sendToUnixSocket(socketPath string, traceBytes []byte) error {
	client := &http.Client{Transport: &http.Transport{
		Dial: func(_, _ string) (net.Conn, error) {
			return net.Dial("unix", socketPath)
		},
	}}
	targetURL := "http://unused/v0.4/traces"
	req, err := http.NewRequest("POST", targetURL, bytes.NewReader(traceBytes))
	if err != nil {
		return fmt.Errorf("Error creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("Error sending request: %w:", err)
	}
	defer resp.Body.Close()
	return nil
}
