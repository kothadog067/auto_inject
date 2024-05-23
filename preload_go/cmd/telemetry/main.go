package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/DataDog/datadog-go/statsd"
	"log"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

type TmpPayload struct {
	LibLanguage string      `json:"lib_language"`
	LibVersion  string      `json:"lib_version"`
	Series      []TmpMetric `json:"series"`
}

type TmpMetric struct {
	Metric string            `json:"metric"`
	Tags   map[string]string `json:"tags,omitempty"`
}

func checkPid(pid int, tags []string, sc *statsd.Client) {
	// Check if the process is still running
	done := make(chan int)
	pChan := make(chan *os.Process)

	go func() {
		select {
		case p := <-pChan:
			fmt.Println("waiting for process to exit...")
			s, err := p.Wait()
			if err != nil {
				log.Println("Error waiting for process: %v", err)
			}
			done <- s.ExitCode()
		}
	}()
	p, err := os.FindProcess(pid)
	if err != nil {
		log.Fatalf("Error finding process: %v", err)
	}
	pChan <- p

	ticker := time.NewTicker(5 * time.Second)
	t := 0
	go func() {
		select {
		case <-ticker.C:
			if t > 2 {
				fmt.Println("stopping time...")
				done <- -999
				ticker.Stop()
				return
			}
			sc.Incr(fmt.Sprintf("dd.instrumentation_telemetry_data.tracers.entry.process_running.%ds", t*5), tags, 1)
			fmt.Println("running...")
			t++
		}
	}()

	select {
	case code := <-done:
		if code == -999 {
			return
		}
		tags = append(tags, fmt.Sprintf("exit_code:%d", code))
		sc.Incr(fmt.Sprintf("dd.instrumentation_telemetry_data.tracers.entry.process_exited", t*5), tags, 1)
	}
}

func main() {
	client, err := statsd.New("0.0.0.0:8125")
	if err != nil {
		log.Fatalf("Error creating DogStatsD client: %v", err)
	}

	reader := bufio.NewReader(os.Stdin)
	var payload TmpPayload
	err = json.NewDecoder(reader).Decode(&payload)
	if err != nil {
		log.Fatalf("Failed to parse JSON: %v", err)
	}

	var libraryTags []string

	// Process each metric
	for _, m := range payload.Series {
		tags := m.Tags
		if tags == nil {
			tags = make(map[string]string)
		}
		tags["lib_language"] = payload.LibLanguage
		tags["lib_version"] = payload.LibVersion

		var tagStrings []string
		for k, v := range tags {
			tagStrings = append(tagStrings, fmt.Sprintf("%s:%s", k, v))
		}
		libraryTags = tagStrings

		err = client.Incr(m.Metric, tagStrings, 1)
		if err != nil {
			log.Fatalf("Error sending metric: %v", err)
		}
	}

	// Check if the process is still running
	pid, err := strconv.Atoi(os.Args[1])
	if err != nil {
		log.Fatalf("Error parsing PID: %v", err)
	}

	ticker := time.NewTicker(5 * time.Second)
	t := 1
	defer ticker.Stop()

	for range ticker.C {
		process, err := os.FindProcess(pid)
		if err != nil {
			fmt.Printf("Failed to find process: %v\n", err)
			os.Exit(1)
		}

		// Check the process state
		err = process.Signal(syscall.Signal(0))
		if err != nil {
			if exitError, ok := err.(*exec.ExitError); ok {
				status := exitError.Sys().(syscall.WaitStatus)
				fmt.Printf("Process %d exited with status: %d\n", pid, status.ExitStatus())
				libraryTags = append(libraryTags, fmt.Sprintf("exit_code:%d", status.ExitStatus()))
			} else {
				fmt.Printf("Process %d is not running: %v\n", pid, err)
			}
			client.Incr("dd.instrumentation_telemetry_data.tracers.entry.process_exited", libraryTags, 1)
			break
		} else {
			if t > 2 {
				fmt.Println("Stopping time...")
				break
			}
			fmt.Println("running... %v", libraryTags)
			client.Incr(fmt.Sprintf("dd.instrumentation_telemetry_data.tracers.entry.process_running.%ds", t*5), libraryTags, 1)
		}
		t += 1
	}

	err = client.Flush()
	if err != nil {
		log.Fatalf("Error closing DogStatsD client: %v", err)
	}
}

func checkProcess(pid int) (syscall.WaitStatus, bool, int) {
	// Find the process by PID
	process, err := os.FindProcess(pid)
	if err != nil {
		fmt.Printf("Error finding process: %v\n", err)
		return syscall.WaitStatus(0), false, -1
	}

	// Check the process status
	err = process.Signal(syscall.Signal(0))
	if err == nil {
		// Process is running
		return syscall.WaitStatus(0), true, 0
	}

	// Process has exited, get the exit status
	ps := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "stat=")
	output, err := ps.Output()
	if err != nil {
		fmt.Printf("Error getting process status: %v\n", err)
		return syscall.WaitStatus(0), false, -1
	}

	// Check if the process is defunct (zombie) or truly exited
	if len(output) > 0 && output[0] == 'Z' {
		fmt.Printf("Process %d is a zombie\n", pid)
		return syscall.WaitStatus(0), false, -1
	}

	// Get the exit code
	var ws syscall.WaitStatus
	processState, err := process.Wait()
	if err != nil {
		fmt.Printf("Error waiting for process: %v\n", err)
		return syscall.WaitStatus(0), false, -1
	}
	ws = processState.Sys().(syscall.WaitStatus)
	exitCode := ws.ExitStatus()

	return ws, false, exitCode
}
