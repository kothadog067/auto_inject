package main

import (
	"fmt"
	"github.com/datadog/preload_go"
	"os"
)

func main() {
	fmt.Println(preload_go.Deny(os.Args[1]))
}
