package docker

import (
	"context"
	"errors"
	"testing"

	"github.com/docker/docker/api/types"
	"github.com/google/go-cmp/cmp"
	"go.uber.org/zap"

	"github.com/datadog/preload_go"
)

func TestConfigPropsFinder_FindEnvAndService(t *testing.T) {
	logger := zap.NewNop()
	const (
		containerIDGood                = "ID123"
		containerIDNone                = "ID456"
		containerIDMulti               = "ID789"
		containerIDError               = "ERROR"
		containerIDPath                = "ID9876"
		containerIDLabeled             = "ID342"
		containerIDNoName              = "IDNONE"
		containerIDNoNameContainerName = "IDNONECONTAINERNAME"
	)
	data := []struct {
		name        string
		env         string
		containerID string
		pi          preload_go.ProcessInfo
		props       preload_go.ConfigProps
		errMsg      string
	}{
		{
			name:        "all_vals",
			env:         "ignore",
			containerID: containerIDGood,
			pi: preload_go.ProcessInfo{
				Envs: []string{
					"DD_ENV=dev",
					"DD_SERVICE=my_service",
					"DD_VERSION=1.0",
				},
			},
			props: preload_go.ConfigProps{
				Env:     "dev",
				Service: "my_service",
				Version: "1.0",
				ContainerProps: preload_go.ContainerProps{
					Labels:    nil,
					Name:      "dd-agent:7",
					ShortName: "dd-agent",
					Tag:       "7",
				},
			},
			errMsg: "",
		},
		{
			name:        "no_env",
			env:         "ignore",
			containerID: containerIDGood,
			pi: preload_go.ProcessInfo{
				Envs: []string{
					"DD_SERVICE=my_service",
					"DD_VERSION=1.0",
				},
			},
			props: preload_go.ConfigProps{
				Env:     "ignore",
				Service: "my_service",
				Version: "1.0",
				ContainerProps: preload_go.ContainerProps{
					Labels:    nil,
					Name:      "dd-agent:7",
					ShortName: "dd-agent",
					Tag:       "7",
				},
			},
			errMsg: "",
		},
		{
			name:        "path_check",
			env:         "prod",
			containerID: containerIDPath,
			pi:          preload_go.ProcessInfo{},
			props: preload_go.ConfigProps{
				Env:     "prod",
				Service: "secret-agent",
				Version: "",
				ContainerProps: preload_go.ContainerProps{
					Labels:    nil,
					Name:      "repo.io/project/secret-agent:20",
					ShortName: "secret-agent",
					Tag:       "20",
				},
			},
			errMsg: "",
		},
		{
			name:        "no_service",
			env:         "ignore",
			containerID: containerIDGood,
			pi: preload_go.ProcessInfo{
				Envs: []string{
					"DD_ENV=dev",
				},
			},
			props: preload_go.ConfigProps{
				Env:     "dev",
				Service: "dd-agent",
				Version: "",
				ContainerProps: preload_go.ContainerProps{
					Labels:    nil,
					Name:      "dd-agent:7",
					ShortName: "dd-agent",
					Tag:       "7",
				},
			},
			errMsg: "",
		},
		{
			name:        "error",
			env:         "ignore",
			containerID: containerIDError,
			pi: preload_go.ProcessInfo{
				Envs: []string{
					"DD_ENV=dev",
				},
			},
			props:  preload_go.ConfigProps{},
			errMsg: "error found",
		},
		{
			name:        "no_container",
			env:         "ignore",
			containerID: containerIDNone,
			pi: preload_go.ProcessInfo{
				Envs: []string{
					"DD_ENV=dev",
				},
			},
			props:  preload_go.ConfigProps{},
			errMsg: "no container found for id ID456",
		},
		{
			name:        "multi_container",
			env:         "ignore",
			containerID: containerIDMulti,
			pi: preload_go.ProcessInfo{
				Envs: []string{
					"DD_ENV=dev",
				},
			},
			props: preload_go.ConfigProps{
				Env:     "dev",
				Service: "dd-agent",
				Version: "",
				ContainerProps: preload_go.ContainerProps{
					Labels:    nil,
					Name:      "dd-agent:7",
					ShortName: "dd-agent",
					Tag:       "7",
				},
			},
			errMsg: "",
		},
		{
			name:        "labels",
			env:         "ignore",
			containerID: containerIDLabeled,
			pi:          preload_go.ProcessInfo{},
			props: preload_go.ConfigProps{
				Env:     "dev",
				Service: "my-service",
				Version: "1.1",
				ContainerProps: preload_go.ContainerProps{
					Labels: map[string]string{
						dockerLabelEnv:     "dev",
						dockerLabelVersion: "1.1",
						dockerLabelService: "my-service",
					},
					Name:      "repo.io/project/labeled-container:10",
					ShortName: "labeled-container",
					Tag:       "10",
				},
			},
			errMsg: "",
		},
		{
			name:        "blank_image_name",
			env:         "ignore",
			containerID: containerIDNoName,
			pi:          preload_go.ProcessInfo{},
			props: preload_go.ConfigProps{
				Env: "ignore",
			},
			errMsg: "",
		},
		{
			name:        "blank_image_name_container_name",
			env:         "ignore",
			containerID: containerIDNoNameContainerName,
			pi:          preload_go.ProcessInfo{},
			props: preload_go.ConfigProps{
				Env:     "ignore",
				Service: "container-name",
			},
			errMsg: "",
		},
	}
	containerLoader := func(ctx context.Context, containerID string, host string) ([]types.Container, error) {
		switch containerID {
		case containerIDGood:
			return []types.Container{
				{
					Image: "dd-agent:7",
				},
			}, nil
		case containerIDPath:
			return []types.Container{
				{
					Image: "repo.io/project/secret-agent:20",
				},
			}, nil
		case containerIDNoName:
			return []types.Container{
				{
					Image: "",
				},
			}, nil
		case containerIDNoNameContainerName:
			return []types.Container{
				{
					Image: "",
					Names: []string{"container-name"},
				},
			}, nil
		case containerIDLabeled:
			return []types.Container{
				{
					Image: "repo.io/project/labeled-container:10",
					Labels: map[string]string{
						dockerLabelEnv:     "dev",
						dockerLabelVersion: "1.1",
						dockerLabelService: "my-service",
					},
				},
			}, nil
		case containerIDNone:
			return nil, nil
		case containerIDMulti:
			return []types.Container{
				{
					Image: "dd-agent:7",
				},
				{
					Image: "java-tracer:1.5",
				},
			}, nil
		}
		return nil, errors.New("error found")
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			cpf := ConfigPropsFinder{
				Logger:          logger,
				ContainerID:     d.containerID,
				Env:             d.env,
				ContainerLoader: containerLoader,
			}
			props, err := cpf.FindEnvAndService(d.pi)
			var errMsg string
			if err != nil {
				errMsg = err.Error()
			}
			if diff := cmp.Diff(props, d.props); diff != "" {
				t.Error(diff)
			}
			if diff := cmp.Diff(errMsg, d.errMsg); diff != "" {
				t.Error(errMsg)
			}
		})
	}
}
