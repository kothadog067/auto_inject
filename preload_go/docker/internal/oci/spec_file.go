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
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/pkg/errors"

	"github.com/opencontainers/runtime-spec/specs-go"
)

type FileSpec struct {
	MemorySpec
	path string
}

// NewFileSpec creates an object that encapsulates a file-backed OCI spec.
// This can be used to read from the file, modify the spec, and write to the
// same file.
func NewFileSpec(filepath string) FileSpec {
	oci := FileSpec{
		path: filepath,
	}

	return oci
}

// Load reads the contents of an OCI spec from file to be referenced internally.
// The file is opened "read-only"
func (s FileSpec) Load() (specs.Spec, error) {
	specFile, err := os.Open(s.path)
	if err != nil {
		return specs.Spec{}, errors.Wrap(err, "error opening OCI specification file")
	}
	defer specFile.Close()

	spec, err := LoadFrom(specFile)
	if err != nil {
		return specs.Spec{}, errors.Wrap(err, "error loading OCI specification from file")
	}
	s.Spec = spec
	return s.Spec, nil
}

// LoadFrom reads the contents of the OCI spec from the specified io.Reader.
func LoadFrom(reader io.Reader) (specs.Spec, error) {
	decoder := json.NewDecoder(reader)

	var spec specs.Spec

	err := decoder.Decode(&spec)
	if err != nil {
		return specs.Spec{}, errors.Wrap(err, "error reading OCI specification")
	}

	return spec, nil
}

// Flush writes the stored OCI specification to the filepath specifed by the path member.
// The file is truncated upon opening, overwriting any existing contents.
func (s FileSpec) Flush() error {
	specFile, err := os.Create(s.path)
	if err != nil {
		return fmt.Errorf("error opening OCI specification file: %w", err)
	}
	defer specFile.Close()

	return flushTo(s.Spec, specFile)
}

// flushTo writes the stored OCI specification to the specified io.Writer.
func flushTo(spec specs.Spec, writer io.Writer) error {
	encoder := json.NewEncoder(writer)

	err := encoder.Encode(spec)
	if err != nil {
		return errors.Wrap(err, "error writing OCI specification")
	}

	return nil
}
