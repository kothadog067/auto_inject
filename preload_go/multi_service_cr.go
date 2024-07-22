package preload_go

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

type MultiServiceConfigReader struct {
	ServiceConfigs []NamedConfig
	Default        ConfigReader
}

var (
	ErrNoConfigFound = errors.New("no config found")
)

func (m MultiServiceConfigReader) GetConfig(ctx context.Context, props ConfigProps) (LibraryConfig, error) {
	// for now, treat each name as a regex
	// take the file name, replace the first argument in the args with it (so you get the full path)
	// and then join the args with a space, and run the regex against it
	cmdLine := make([]string, len(props.ProcessProps.Args))
	copy(cmdLine, props.ProcessProps.Args)
	cmdLine[0] = props.ProcessProps.Path
	cmd := strings.Join(cmdLine, " ")
	for _, nc := range m.ServiceConfigs {
		if match, _ := regexp.MatchString(nc.Name, cmd); match {
			return nc.Config, nil
		}
	}

	// didn't find anything, just use the default
	if m.Default == nil {
		return LibraryConfig{}, ErrNoConfigFound
	}
	return m.Default.GetConfig(ctx, props)
}
