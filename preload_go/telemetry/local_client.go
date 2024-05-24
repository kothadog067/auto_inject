package telemetry

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"syscall"

	"go.uber.org/zap"
)

const (
	SERVICE_INFO_MARKER   byte = 1
	TRACER_VERSION_MARKER byte = 2
	LANG_MARKER           byte = 3
	LANG_VERSION_MARKER   byte = 4
	STATUS_MARKER         byte = 5
	PROCESS_TIMED_OUT     byte = 6
	IGNORED               byte = 7
)

type LocalTelemetryClient struct {
	Writer io.WriteCloser
}

func NewNoopLocalClient() *LocalTelemetryClient {
	return &LocalTelemetryClient{
		Writer: Discard,
	}
}

func NewPipeFdLocalClient(fd int) *LocalTelemetryClient {
	return &LocalTelemetryClient{
		Writer: &PipeWriter{Fd: fd},
	}
}

func NewCaptureLocalClient() *LocalTelemetryClient {
	return &LocalTelemetryClient{
		Writer: WriterNopCloser{bytes.NewBuffer(nil)},
	}
}

func (c *LocalTelemetryClient) Close() error {
	return c.Writer.Close()
}

func (c *LocalTelemetryClient) WriteServiceInfo(serviceInfo ServiceInfo) (err error) {
	_, err = c.Writer.Write(serializeJsonMessage(SERVICE_INFO_MARKER, &serviceInfo))
	return err
}

func (c *LocalTelemetryClient) WriteTracerVersion(tracerVersion string) (err error) {
	_, err = c.Writer.Write(serializeJsonMessage(TRACER_VERSION_MARKER, &tracerVersion))
	return err
}

func (c *LocalTelemetryClient) WriteLanguage(language string) (err error) {
	_, err = c.Writer.Write(serializeJsonMessage(LANG_MARKER, &language))
	return err
}

func (c *LocalTelemetryClient) WriteLanguageVersion(languageVersion string) (err error) {
	_, err = c.Writer.Write(serializeJsonMessage(LANG_VERSION_MARKER, &languageVersion))
	return err
}

func (c *LocalTelemetryClient) WriteStatus(status string) (err error) {
	_, err = c.Writer.Write(serializeJsonMessage(STATUS_MARKER, &status))
	return err
}

func (c *LocalTelemetryClient) WriteIgnored() (err error) {
	_, err = c.Writer.Write([]byte{IGNORED, '\n'})
	return err
}

func serializeJsonMessage(marker byte, data any) []byte {
	b, _ := json.Marshal(data)
	line := append([]byte{marker}, b...)
	line = append(line, '\n')
	return line
}

type LocalTelemetryReceiver struct {
	Reader io.ReadCloser
	Logger *zap.Logger
	dataMu sync.Mutex
	data   telemetryData
}

func (r *LocalTelemetryReceiver) Close() error {
	return r.Reader.Close()
}

type telemetryData struct {
	info            TelemetryInfo
	platform        string
	status          string
	processTimedOut bool
	ignored         bool
}

func (s *LocalTelemetryReceiver) waitForData(ctx context.Context) telemetryData {
	reader := bufio.NewReader(s.Reader)
	for {
		line, err := readLine(ctx, reader)
		if err != nil {
			break
		}
		if len(line) == 0 {
			s.Logger.Debug("local telemetry receiver: received empty line")
			continue
		}
		marker := line[0]
		msg := line[1:]
		s.Logger.Debug("handling line", zap.Uint8("marker", marker), zap.String("msg", string(msg)))
		err = s.handleLine(marker, msg)
		if err != nil {
			s.Logger.Debug("local telemetry receiver: failed message unmarshalling", zap.Uint8("marker", marker), zap.Error(err))
		}

		switch marker {
		case STATUS_MARKER, PROCESS_TIMED_OUT, IGNORED:
			break
		}
	}
	return s.readData()
}

func (s *LocalTelemetryReceiver) handleLine(marker byte, msg []byte) (err error) {
	s.dataMu.Lock()
	defer s.dataMu.Unlock()
	switch marker {
	case SERVICE_INFO_MARKER:
		err = json.Unmarshal(msg, &s.data.info.Si)
	case TRACER_VERSION_MARKER:
		err = json.Unmarshal(msg, &s.data.info.Ti.TracerVersion)
	case LANG_MARKER:
		err = json.Unmarshal(msg, &s.data.info.Ti.Language)
	case LANG_VERSION_MARKER:
		err = json.Unmarshal(msg, &s.data.info.Ti.LanguageVersion)
	case STATUS_MARKER:
		err = json.Unmarshal(msg, &s.data.status)
	case PROCESS_TIMED_OUT:
		err = json.Unmarshal(msg, &s.data.processTimedOut)
	case IGNORED:
		s.data.ignored = true
		err = nil
	default:
		err = fmt.Errorf("unrecognozed marker byte %v", marker)
	}
	return err
}

func (s *LocalTelemetryReceiver) readData() telemetryData {
	s.dataMu.Lock()
	defer s.dataMu.Unlock()
	NormalizeTelemetryInfo(&s.data.info)
	return s.data
}

// readLine is a read operation that can be interrupted by the context
func readLine(ctx context.Context, reader *bufio.Reader) (line []byte, err error) {
	type result struct {
		b []byte
		e error
	}
	done := make(chan result, 1)
	go func() {
		defer close(done)
		line, err := reader.ReadBytes('\n')
		done <- result{line, err}
	}()
	select {
	case r := <-done:
		return r.b, r.e
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

var _ io.WriteCloser = (*PipeWriter)(nil)

type PipeWriter struct {
	Fd int
}

func (p *PipeWriter) Write(b []byte) (n int, err error) {
	n, err = syscall.Write(p.Fd, b)
	if n < 0 {
		n = 0
	}
	return n, err
}

func (p *PipeWriter) Close() error {
	return syscall.Close(p.Fd)
}

var _ io.ReadCloser = (*PipeReader)(nil)

type PipeReader struct {
	fd int
}

func (p *PipeReader) Read(b []byte) (n int, err error) {
	n, err = syscall.Read(p.fd, b)
	if n < 0 {
		n = 0
	}
	return n, err
}

func (p *PipeReader) Close() error {
	return syscall.Close(p.fd)
}

var Discard io.WriteCloser = WriterNopCloser{io.Discard}

type WriterNopCloser struct {
	io.Writer
}

func (WriterNopCloser) Close() error { return nil }
