package telemetry

import (
	"context"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func makeTestLocalTelemetryPair(t *testing.T) (*LocalTelemetryClient, *LocalTelemetryReceiver) {
	fdPair := [2]int{}
	err := syscall.Pipe(fdPair[:])
	assert.NoError(t, err)

	err = syscall.SetNonblock(fdPair[1], true)
	assert.NoError(t, err)

	c := &LocalTelemetryClient{
		Writer: &PipeWriter{
			Fd: fdPair[1],
		},
	}
	r := &LocalTelemetryReceiver{
		Reader: &PipeReader{
			fd: fdPair[0],
		},
		Logger: zap.NewExample(),
	}
	return c, r
}

func TestLocalClientServerComm(t *testing.T) {
	c, r := makeTestLocalTelemetryPair(t)
	defer func() {
		assert.NoError(t, c.Close())
	}()
	defer func() {
		assert.NoError(t, r.Close())
	}()

	done := make(chan struct{})
	go func() {
		defer close(done)
		var err error
		err = c.WriteServiceInfo(ServiceInfo{
			Service: "foo",
			Env:     "prod",
			Version: "1.0",
		})
		assert.NoError(t, err)

		err = c.WriteLanguage("go")
		assert.NoError(t, err)

		err = c.WriteLanguageVersion("1.21")
		assert.NoError(t, err)

		err = c.WriteTracerVersion("1.2")
		assert.NoError(t, err)

		err = c.WriteStatus("success")
		assert.NoError(t, err)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	data := r.waitForData(ctx)
	assert.Equal(t, telemetryData{
		info: TelemetryInfo{
			Si: ServiceInfo{
				Service: "foo", Env: "prod", Version: "1.0",
			},
			Ti: TracerInfo{
				Language: "go", TracerVersion: "1.2", LanguageVersion: "1.21",
			},
		},
		platform: "",
		status:   "success",
	}, data)
	<-done
}

func TestLocalClientTimeout(t *testing.T) {
	c, r := makeTestLocalTelemetryPair(t)
	defer func() {
		assert.NoError(t, c.Close())
	}()
	defer func() {
		assert.NoError(t, r.Close())
	}()

	err := c.WriteServiceInfo(ServiceInfo{
		Service: "foo",
		Env:     "prod",
		Version: "1.0",
	})
	assert.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	data := r.waitForData(ctx)
	assert.Equal(t, telemetryData{
		info: TelemetryInfo{
			Si: ServiceInfo{Service: "foo", Env: "prod", Version: "1.0"},
			Ti: TracerInfo{Language: "UNKNOWN", TracerVersion: "UNKNOWN", LanguageVersion: "UNKNOWN"},
		},
	}, data)
}

func TestLocalClientClosedWriter(t *testing.T) {
	c, r := makeTestLocalTelemetryPair(t)
	defer func() {
		assert.NoError(t, r.Close())
	}()
	assert.NoError(t, c.Close())

	done := make(chan struct{})
	go func() {
		defer close(done)
		var err error
		err = c.WriteServiceInfo(ServiceInfo{
			Service: "foo",
			Env:     "prod",
			Version: "1.0",
		})
		assert.ErrorIs(t, err, syscall.EBADF)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	data := r.waitForData(ctx)
	assert.Equal(t, telemetryData{
		info: TelemetryInfo{
			Si: ServiceInfo{Service: "UNKNOWN"},
			Ti: TracerInfo{Language: "UNKNOWN", TracerVersion: "UNKNOWN", LanguageVersion: "UNKNOWN"},
		},
	}, data)
	<-done
}

func TestLocalClientClosedReader(t *testing.T) {
	c, r := makeTestLocalTelemetryPair(t)
	defer func() {
		assert.NoError(t, c.Close())
	}()
	assert.NoError(t, r.Close())

	done := make(chan struct{})
	go func() {
		defer close(done)
		var err error
		err = c.WriteServiceInfo(ServiceInfo{
			Service: "foo",
			Env:     "prod",
			Version: "1.0",
		})
		assert.ErrorIs(t, err, syscall.EPIPE)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	data := r.waitForData(ctx)
	assert.Equal(t, telemetryData{
		info: TelemetryInfo{
			Si: ServiceInfo{Service: "UNKNOWN"},
			Ti: TracerInfo{Language: "UNKNOWN", TracerVersion: "UNKNOWN", LanguageVersion: "UNKNOWN"},
		},
	}, data)
	<-done
}

func TestIgnored(t *testing.T) {
	c, r := makeTestLocalTelemetryPair(t)
	defer func() {
		assert.NoError(t, c.Close())
	}()

	defer func() {
		assert.NoError(t, r.Close())
	}()

	err := c.WriteServiceInfo(ServiceInfo{
		Service: "foo",
		Env:     "prod",
		Version: "1.0",
	})
	assert.NoError(t, err)
	err = c.WriteIgnored()
	assert.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	data := r.waitForData(ctx)
	assert.Equal(t, telemetryData{
		info: TelemetryInfo{
			Si: ServiceInfo{Service: "foo", Env: "prod", Version: "1.0"},
			Ti: TracerInfo{Language: "UNKNOWN", TracerVersion: "UNKNOWN", LanguageVersion: "UNKNOWN"},
		},
		ignored: true,
	}, data)
}
