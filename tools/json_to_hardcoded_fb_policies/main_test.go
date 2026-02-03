// Unless explicitly stated otherwise all files in this repository are licensed
// under the Apache 2.0 License. This product includes software developed at
// Datadog (https://www.datadoghq.com/).
//
// Copyright 2025-Present Datadog, Inc.
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Datadog/auto_inject/tools/json_to_hardcoded_fb_policies/converter"

	flatbuffers "github.com/google/flatbuffers/go"
)

func TestGenerateCHeader(t *testing.T) {
	tests := []struct {
		name     string
		varName  string
		data     []byte
		contains []string // strings that should be in the output
	}{
		{
			name:    "Empty data",
			varName: "test_var",
			data:    []byte{},
			contains: []string{
				"#pragma once",
				"#include <stdint.h>",
				"const uint8_t test_var[] = {",
				"const unsigned int test_var_len = 0;",
			},
		},
		{
			name:    "Single byte",
			varName: "single_byte",
			data:    []byte{0x42},
			contains: []string{
				"#pragma once",
				"const uint8_t single_byte[] = {",
				"0x42",
				"const unsigned int single_byte_len = 1;",
			},
		},
		{
			name:    "Multiple bytes",
			varName: "multi_bytes",
			data:    []byte{0x01, 0x02, 0x03, 0x04, 0x05},
			contains: []string{
				"0x01",
				"0x02",
				"0x03",
				"0x04",
				"0x05",
				"const unsigned int multi_bytes_len = 5;",
			},
		},
		{
			name:    "Exactly 12 bytes (one line)",
			varName: "twelve_bytes",
			data:    []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0A, 0x0B},
			contains: []string{
				"0x00",
				"0x0B",
				"const unsigned int twelve_bytes_len = 12;",
			},
		},
		{
			name:    "More than 12 bytes (multiple lines)",
			varName: "many_bytes",
			data:    []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0A, 0x0B, 0x0C, 0x0D},
			contains: []string{
				"0x00",
				"0x0D",
				"const unsigned int many_bytes_len = 14;",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateCHeader(tt.varName, tt.data)

			// Check that all expected strings are present
			for _, expected := range tt.contains {
				if !strings.Contains(result, expected) {
					t.Errorf("generateCHeader() output missing expected string: %q\nGot: %s", expected, result)
				}
			}

			// Verify header structure
			if !strings.HasPrefix(result, "#pragma once") {
				t.Errorf("Header should start with #pragma once")
			}

			if !strings.Contains(result, "#include <stdint.h>") {
				t.Errorf("Header should include stdint.h")
			}

			// Verify it ends with length declaration
			if !strings.HasSuffix(strings.TrimSpace(result), ";") {
				t.Errorf("Header should end with semicolon")
			}
		})
	}
}

func TestGenerateCHeaderFormatting(t *testing.T) {
	// Test that the formatting is correct for edge cases
	data := make([]byte, 25) // 2 lines + 1 byte
	for i := range data {
		data[i] = byte(i)
	}

	result := generateCHeader("format_test", data)

	// Count newlines to verify formatting
	lines := strings.Split(result, "\n")

	// Should have proper structure
	foundArrayStart := false
	foundArrayEnd := false

	for _, line := range lines {
		if strings.Contains(line, "format_test[] = {") {
			foundArrayStart = true
		}
		if strings.Contains(line, "};") {
			foundArrayEnd = true
		}
	}

	if !foundArrayStart {
		t.Errorf("Array start not found in output")
	}
	if !foundArrayEnd {
		t.Errorf("Array end not found in output")
	}

	// Verify all bytes are represented as hex
	if !strings.Contains(result, "0x") {
		t.Errorf("Missing hex formatting in output")
	}
}

func TestPathParsing(t *testing.T) {
	tests := []struct {
		name             string
		outputHeaderFile string
		expectedOutDir   string
		expectedBaseName string
	}{
		{
			name:             "Simple filename",
			outputHeaderFile: "output.h",
			expectedOutDir:   "./",
			expectedBaseName: "output",
		},
		{
			name:             "Relative path",
			outputHeaderFile: "out/hardcoded.h",
			expectedOutDir:   "out/",
			expectedBaseName: "hardcoded",
		},
		{
			name:             "Nested path",
			outputHeaderFile: "some/deep/path/file.h",
			expectedOutDir:   "some/deep/path/",
			expectedBaseName: "file",
		},
		{
			name:             "No extension",
			outputHeaderFile: "out/filename",
			expectedOutDir:   "out/",
			expectedBaseName: "filename",
		},
		{
			name:             "Multiple dots",
			outputHeaderFile: "out/my.file.name.h",
			expectedOutDir:   "out/",
			expectedBaseName: "my.file.name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Extract directory and base filename from output path
			lastSlash := strings.LastIndex(tt.outputHeaderFile, "/")
			var outDir, baseName string
			if lastSlash == -1 {
				outDir = "./"
				baseName = tt.outputHeaderFile
			} else {
				outDir = tt.outputHeaderFile[:lastSlash+1]
				baseName = tt.outputHeaderFile[lastSlash+1:]
			}

			// Remove .h extension if present
			baseName = strings.TrimSuffix(baseName, ".h")

			if outDir != tt.expectedOutDir {
				t.Errorf("Expected outDir=%q, got %q", tt.expectedOutDir, outDir)
			}
			if baseName != tt.expectedBaseName {
				t.Errorf("Expected baseName=%q, got %q", tt.expectedBaseName, baseName)
			}
		})
	}
}

func TestWriteBufferToFile(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()

	testData := []byte{0x01, 0x02, 0x03, 0x04, 0x05}
	fileName := "test.bin"
	outDir := tempDir + "/"

	writeBufferToFile(testData, fileName, outDir)

	// Verify file was created
	filePath := filepath.Join(outDir, "out", fileName)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Errorf("File was not created: %s", filePath)
	}

	// Verify file contents
	contents, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("Failed to read created file: %v", err)
	}

	if len(contents) != len(testData) {
		t.Errorf("File size mismatch: expected %d, got %d", len(testData), len(contents))
	}

	for i, b := range testData {
		if contents[i] != b {
			t.Errorf("Byte mismatch at index %d: expected 0x%02X, got 0x%02X", i, b, contents[i])
		}
	}
}

func TestFinalizePolicies(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()

	// Create a simple flatbuffer
	builder := flatbuffers.NewBuilder(1024)

	// Create a simple offset (we don't need valid policy data for this test)
	testStr := builder.CreateString("test")
	builder.Finish(testStr)

	fileName := "test_output"
	outDir := tempDir + "/"

	finalizePolicies(builder, testStr, fileName, outDir)

	// Verify header file was created
	headerPath := filepath.Join(outDir, fileName+".h")
	if _, err := os.Stat(headerPath); os.IsNotExist(err) {
		t.Errorf("Header file was not created: %s", headerPath)
	}

	// Verify binary file was created
	binPath := filepath.Join(outDir, "out", fileName+".bin")
	if _, err := os.Stat(binPath); os.IsNotExist(err) {
		t.Errorf("Binary file was not created: %s", binPath)
	}

	// Read and verify header content
	headerContent, err := os.ReadFile(headerPath)
	if err != nil {
		t.Fatalf("Failed to read header file: %v", err)
	}

	headerStr := string(headerContent)
	if !strings.Contains(headerStr, "#pragma once") {
		t.Errorf("Header missing #pragma once")
	}
	if !strings.Contains(headerStr, "hardcoded_policies") {
		t.Errorf("Header missing variable name")
	}
}

func TestIntegrationWithSampleJSON(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()

	// Create a sample JSON file
	sampleJSON := converter.JSONPolicies{
		Policies: []converter.JSONPolicy{
			{
				Skip:        true,
				Description: "Test policy",
				Runtime:     "all",
				Conditions: []converter.JSONCondition{
					{
						Description: "Test condition",
						Values: []converter.JSONPathValue{
							{
								Value_type:   "exe_full_path",
								Value:        "/usr/bin/test",
								Cmp_strategy: "equals",
							},
						},
					},
				},
			},
		},
	}

	jsonBytes, err := json.MarshalIndent(sampleJSON, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal JSON: %v", err)
	}

	inputPath := filepath.Join(tempDir, "test_input.json")
	if err := os.WriteFile(inputPath, jsonBytes, 0644); err != nil {
		t.Fatalf("Failed to write test JSON: %v", err)
	}

	// Test the conversion process
	var policies converter.JSONPolicies
	if err := json.Unmarshal(jsonBytes, &policies); err != nil {
		t.Fatalf("Failed to parse test JSON: %v", err)
	}

	builder := flatbuffers.NewBuilder(1024)
	offset, err := policies.ConvertToWLS(builder)
	if err != nil {
		t.Fatalf("Failed to convert policies: %v", err)
	}

	outputDir := tempDir + "/"
	baseName := "test_output"

	finalizePolicies(builder, offset, baseName, outputDir)

	// Verify outputs exist
	headerPath := filepath.Join(outputDir, baseName+".h")
	if _, err := os.Stat(headerPath); os.IsNotExist(err) {
		t.Errorf("Integration test: header file was not created")
	}

	// Read and verify header has expected structure
	headerContent, err := os.ReadFile(headerPath)
	if err != nil {
		t.Fatalf("Failed to read integration test header: %v", err)
	}

	headerStr := string(headerContent)
	requiredElements := []string{
		"#pragma once",
		"#include <stdint.h>",
		"const uint8_t hardcoded_policies[]",
		"const unsigned int hardcoded_policies_len",
	}

	for _, elem := range requiredElements {
		if !strings.Contains(headerStr, elem) {
			t.Errorf("Integration test: header missing required element: %q", elem)
		}
	}
}
