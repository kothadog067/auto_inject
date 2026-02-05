// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache License Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2016-present Datadog, Inc.

//go:build !windows

package main

import (
	"context"
	"fmt"

	"github.com/DataDog/datadog-agent/pkg/fleet/installer/packages/apminject"
)

// newHostInstaller returns an InjectorInstaller configured for host-only instrumentation.
func newHostInstaller() *apminject.InjectorInstaller {
	installer := apminject.NewInstaller()
	installer.Env.InstallScript.APMInstrumentationEnabled = "host"
	return installer
}

// installLibinject adds the Datadog libinject library to /etc/ld.so.preload
func installLibinject() error {
	debugf("installing libinject")
	installer := newHostInstaller()
	ctx := context.Background()

	debugf("instrumenting ld.so.preload")
	if err := installer.Instrument(ctx); err != nil {
		return fmt.Errorf("failed to instrument: %w", err)
	}
	installer.Finish(nil)

	fmt.Println("Successfully installed Datadog libinject to ld.so.preload")
	return nil
}

// uninstallLibinject removes the Datadog libinject library from /etc/ld.so.preload
func uninstallLibinject() error {
	debugf("uninstalling libinject")
	installer := newHostInstaller()
	ctx := context.Background()

	debugf("uninstrumenting ld.so.preload")
	if err := installer.Uninstrument(ctx); err != nil {
		return fmt.Errorf("failed to uninstrument: %w", err)
	}
	installer.Finish(nil)

	fmt.Println("Successfully removed Datadog libinject from ld.so.preload")
	return nil
}
