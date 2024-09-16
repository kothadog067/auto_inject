package main

import (
	"fmt"
	"os"

	"github.com/datadog/preload_go"
)

func main() {
	fmt.Println(preload_go.Deny(os.Args[1], os.Args))
}
