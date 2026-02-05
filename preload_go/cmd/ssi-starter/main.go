// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache License Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2016-present Datadog, Inc.

//go:build !windows

// Package main implements ssi-starter, a tool to manage Datadog libinject in /etc/ld.so.preload
package main

import (
	"fmt"
	"os"

	"github.com/datadog/preload_go/version"
)

var debugEnabled bool

func debugf(format string, args ...any) {
	if debugEnabled {
		fmt.Fprintf(os.Stderr, "debug: "+format+"\n", args...)
	}
}

func main() {
	debugEnabled = os.Getenv("DD_LOG_LEVEL") == "debug"

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "install":
		err = installLibinject()
	case "uninstall":
		err = uninstallLibinject()
	case "version":
		fmt.Printf("ssi-starter version %s\n", version.InjectorVersion)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("ssi-starter - Tool to manage Datadog libinject in /etc/ld.so.preload")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  ssi-starter install    Add Datadog libinject to ld.so.preload")
	fmt.Println("  ssi-starter uninstall  Remove Datadog libinject from ld.so.preload")
	fmt.Println("  ssi-starter version    Show version information")
	fmt.Println("  ssi-starter help       Show this help message")
}
