package docker

import (
	"context"
	"fmt"
	"github.com/datadog/preload_go"
	"testing"
)

func TestDefaultConfigurator_Config(t *testing.T) {
	dc := DefaultConfigurator{CR: preload_go.DefaultConfigReader{}}
	cu, err := dc.Config(context.Background(), []string{"/usr/local/bin/java.sh", "-jar", "./app.jar", "--port=80"}, nil)
	fmt.Println(cu)
	fmt.Println(err)
}
