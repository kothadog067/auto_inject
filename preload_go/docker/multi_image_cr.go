package docker

import (
	"context"
	"strings"

	"github.com/datadog/preload_go"
)

type MultiImageConfigReader struct {
	ImageConfigs []preload_go.NamedConfig
	Default      preload_go.ConfigReader
}

func (m MultiImageConfigReader) GetConfig(ctx context.Context, props preload_go.ConfigProps) (preload_go.LibraryConfig, error) {
	// check to see if there's a config in there for:
	//  - the full name of an image with tag
	//  - the short name of an image with tag
	//  - the full name of an image without tag
	//  - the short name of an image without tag
	nameNoTag, _, _ := strings.Cut(props.ContainerProps.Name, ":")
	options := []string{
		props.ContainerProps.Name,
		props.ContainerProps.ShortName + ":" + props.ContainerProps.Tag,
		nameNoTag,
		props.ContainerProps.ShortName,
	}
	for _, v := range options {
		for _, nc := range m.ImageConfigs {
			if v == nc.Name {
				return nc.Config, nil
			}
		}
	}

	// didn't find anything, just use the default
	if m.Default == nil {
		return preload_go.LibraryConfig{}, preload_go.ErrNoConfigFound
	}
	return m.Default.GetConfig(ctx, props)
}
