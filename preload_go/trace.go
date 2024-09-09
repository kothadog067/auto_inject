package preload_go

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/security"
	"github.com/datadog/preload_go/trace"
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
	EffectiveUID      string
	EffectiveUser     string
	RealUID           string
	RealUser          string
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

func getUIDFromStatus(pid int) (string, string, error) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return "", "", fmt.Errorf("could not open status file: %v", err)
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "Uid:") {
			fields := strings.Fields(line)
			if len(fields) < 5 {
				return "", "", fmt.Errorf("invalid uid format")
			}
			return fields[1], fields[2], nil
		}
	}

	return "", "", fmt.Errorf("UID not found in status file")
}

func getProcInfos(logger *zap.Logger, pid int, startOffset, clkTck int64) (procInfo ProcInfo, err error) {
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
		logger.Error("Error resolving symlink for exe", zap.Error(err))
	}

	procInfo.CommandWorkingDir, err = filepath.EvalSymlinks(fmt.Sprintf("/proc/%d/cwd", pid))
	if err != nil {
		logger.Error("Error resolving symlink for cwd", zap.Error(err))
	}

	// TODO on kernels <= 2.6, the start time is in jiffies
	startTime, err := strconv.ParseInt(stats[21], 10, 64)
	if err != nil {
		return
	}
	procInfo.StartTimeNs = startOffset + (startTime * 1e9 / clkTck)
	procInfo.DurationNs = time.Now().UnixNano() - procInfo.StartTimeNs
	utime, err := strconv.ParseInt(stats[13], 10, 64)
	if err != nil {
		return
	}
	procInfo.UserTimeNs = int64(utime * 1e9 / clkTck)
	stime, err := strconv.ParseInt(stats[14], 10, 64)
	if err != nil {
		return
	}
	procInfo.SystemTimeNs = int64(stime * 1e9 / clkTck)

	procInfo.RealUID, procInfo.EffectiveUID, err = getUIDFromStatus(pid)
	if err != nil {
		return
	}

	var realUser, effectiveUser *user.User
	realUser, err = user.LookupId(procInfo.RealUID)
	if err != nil {
		return
	}
	effectiveUser, err = user.LookupId(procInfo.EffectiveUID)
	if err != nil {
		return
	}
	procInfo.RealUser = realUser.Username
	procInfo.EffectiveUser = effectiveUser.Username
	return
}

func getUint64FromEnv(varName string) (uint64, error) {
	id := os.Getenv(varName)
	if id == "" {
		return 0, fmt.Errorf("missing %s", varName)
	}
	return strconv.ParseUint(id, 10, 64)
}

func getInt64FromEnv(varName string) (int64, error) {
	id := os.Getenv(varName)
	if id == "" {
		return 0, fmt.Errorf("missing %s", varName)
	}
	return strconv.ParseInt(id, 10, 64)
}

func bestEffortParentID() (uint64, error) {
	statPath := fmt.Sprintf("/proc/%d/stat", os.Getppid())
	statData, err := ioutil.ReadFile(statPath)
	if err != nil {
		return 0, fmt.Errorf("Error reading stat file: %v\n", err)
	}
	fields := strings.Fields(string(statData))
	if len(fields) < 4 {
		return 0, fmt.Errorf("Invalid stat file format")
	}
	gppid, err := strconv.Atoi(fields[3])
	if err != nil {
		return 0, fmt.Errorf("Error parsing parent process id: %v\n", err)
	}
	return uint64(gppid), nil
}

func TraceCmd(args []string, logger *zap.Logger) error {
	logger.Debug("env", zap.Any("env", security.FilterEnvs(os.Environ())))
	traceId, err := getUint64FromEnv("DD_TRACE_ID")
	if err != nil {
		return err
	}
	parentId, err := getUint64FromEnv("DD_PARENT_PID")
	if err != nil {
		parentId, err = bestEffortParentID()
		if err != nil {
			return err
		}
	}
	startOffset, err := getInt64FromEnv("DD_OFFSET")
	if err != nil {
		return err
	}
	clkTck, err := getInt64FromEnv("DD_SC_CLK_TCK")
	if err != nil {
		return err
	}

	procInfo, err := getProcInfos(logger, os.Getppid(), startOffset, clkTck)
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
			"_dd.top_level":         1,
			"_sampling_priority_v1": 1,
			"cpu.system_ms":         float64(procInfo.SystemTimeNs) / 1e6,
			"cpu.user_ms":           float64(procInfo.UserTimeNs) / 1e6,
		},
		Meta: map[string]string{
			"file_path":           procInfo.FilePath,
			"command_working_dir": procInfo.CommandWorkingDir,
			"command_line":        strings.Join(procInfo.CommandLine, " "),
			"user.real_uid":       procInfo.RealUID,
			"user.real_user":      procInfo.RealUser,
			"user.effective_uid":  procInfo.EffectiveUID,
			"user.effective_user": procInfo.EffectiveUser,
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
		return fmt.Errorf("Error sending request: %w", err)
	}
	defer resp.Body.Close()
	return nil
}
