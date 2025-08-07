//go:build linux

/*
# Copyright (c) 2021, NVIDIA CORPORATION.  All rights reserved.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
*/

package oci

import (
	"fmt"

	"go.uber.org/zap"

	"github.com/datadog/preload_go/docker/internal/lookup"
)

// NewLowLevelRuntime creates a Runtime that wraps a low-level runtime executable.
// The executable specified is taken from the list of supplied candidates, with the first match
// present in the PATH being selected. A logger is also specified.
func NewLowLevelRuntime(logger *zap.Logger, candidates []string) (Runtime, error) {
	runtimePath, err := findRuntime(logger, candidates)
	if err != nil {
		return nil, fmt.Errorf("error locating runtime: %w", err)
	}

	logger.Info("Using low-level runtime", zap.String("runtime", runtimePath))
	return NewRuntimeForPath(logger, runtimePath)
}

// findRuntime checks elements in a list of supplied candidates for a matching executable in the PATH.
// The absolute path to the first match is returned.
func findRuntime(logger *zap.Logger, candidates []string) (string, error) {
	if len(candidates) == 0 {
		return "", fmt.Errorf("at least one runtime candidate must be specified")
	}

	locator := lookup.NewExecutableLocator(logger, "/")
	for _, candidate := range candidates {
		logger.Debug("Looking for runtime binary", zap.String("binary_name", candidate))
		targets, err := locator.Locate(candidate)
		if err == nil && len(targets) > 0 {
			logger.Debug("Found runtime binary", zap.String("full_binary_name", targets[0]))
			return targets[0], nil
		}
		logger.Debug("Runtime binary not found", zap.String("binary_name", candidate), zap.Error(err), zap.Strings("targets", targets))
	}

	return "", fmt.Errorf("no runtime binary found from candidate list: %v", candidates)
}
