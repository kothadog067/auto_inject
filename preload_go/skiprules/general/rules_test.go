//go:build linux

package general

import (
	"testing"
)

func TestCheckGlobalDenyCommand(t *testing.T) {
	testCases := []struct {
		command  string
		expected bool
	}{
		// Java tools
		{"jps", true},
		{"jstack", true},
		{"jmap", true},
		{"javac", true},
		{"java", false}, // java is not in deny list, only tools

		// AWS/Cloud tools
		{"amazon-ssm-agent", true},

		// Package management
		{"apt-check", true},
		{"dpkg-status", true},

		// Non-existent commands
		{"myapp", false},
		{"customservice", false},
	}

	for _, tc := range testCases {
		t.Run(tc.command, func(t *testing.T) {
			result := CheckGlobalDenyCommand(tc.command)
			if result != tc.expected {
				t.Errorf("CheckGlobalDenyCommand(%q) = %v, expected %v", tc.command, result, tc.expected)
			}
		})
	}
}

func TestCheckShellScriptDeny(t *testing.T) {
	testCases := []struct {
		script   string
		expected bool
	}{
		// Kafka scripts
		{"kafka-cluster.sh", true},
		{"kafka-topics.sh", true},
		{"kafka-console-consumer.sh", true},

		// Elasticsearch
		{"elasticsearch", true},
		{"elasticsearch-keystore", true},

		// Non-denied scripts
		{"myapp.sh", false},
		{"start.sh", false},
	}

	for _, tc := range testCases {
		t.Run(tc.script, func(t *testing.T) {
			result := CheckShellScriptDeny(tc.script)
			if result != tc.expected {
				t.Errorf("CheckShellScriptDeny(%q) = %v, expected %v", tc.script, result, tc.expected)
			}
		})
	}
}

func TestCheckForbiddenDirectory(t *testing.T) {
	testCases := []struct {
		path        string
		expectDeny  bool
		expectMatch string
	}{
		{"/opt/datadog-agent/bin/agent", true, "/opt/datadog-agent"},
		{"/opt/datadog-packages/lib/example", true, "/opt/datadog-packages"},
		{"/etc/datadog-agent/config", true, "/etc/datadog-agent"},
		{"/usr/bin/myapp", false, ""},
		{"/opt/myapp/bin/service", false, ""},
	}

	for _, tc := range testCases {
		t.Run(tc.path, func(t *testing.T) {
			deny, match := CheckForbiddenDirectory(tc.path)
			if deny != tc.expectDeny {
				t.Errorf("CheckForbiddenDirectory(%q) deny = %v, expected %v", tc.path, deny, tc.expectDeny)
			}
			if match != tc.expectMatch {
				t.Errorf("CheckForbiddenDirectory(%q) match = %q, expected %q", tc.path, match, tc.expectMatch)
			}
		})
	}
}

func TestIsSystemDirectory(t *testing.T) {
	testCases := []struct {
		path     string
		expected bool
	}{
		{"/bin/bash", true},
		{"/usr/bin/python", true},
		{"/sbin/init", true},
		{"/usr/sbin/service", true},
		{"/opt/myapp/bin/service", false},
		{"/home/user/script", false},
	}

	for _, tc := range testCases {
		t.Run(tc.path, func(t *testing.T) {
			result := IsSystemDirectory(tc.path)
			if result != tc.expected {
				t.Errorf("IsSystemDirectory(%q) = %v, expected %v", tc.path, result, tc.expected)
			}
		})
	}
}

func TestCheckSparkLauncher(t *testing.T) {
	testCases := []struct {
		name        string
		args        []string
		expectDeny  bool
		expectMatch string
	}{
		{
			name:        "Spark launcher",
			args:        []string{"java", "-cp", "/opt/spark/jars/*", "org.apache.spark.launcher.Main"},
			expectDeny:  true,
			expectMatch: "org.apache.spark.launcher.Main",
		},
		{
			name:        "Databricks job",
			args:        []string{"java", "-cp", "/databricks/jars/*", "com.databricks.backend.daemon.driver.DriverDaemon"},
			expectDeny:  false, // excluded by DriverDaemon pattern
			expectMatch: "",
		},
		{
			name:       "Non-Spark application",
			args:       []string{"java", "-jar", "myapp.jar"},
			expectDeny: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			deny, match := CheckSparkLauncher(tc.args)
			if deny != tc.expectDeny {
				t.Errorf("CheckSparkLauncher(%v) deny = %v, expected %v", tc.args, deny, tc.expectDeny)
			}
			if match != tc.expectMatch {
				t.Errorf("CheckSparkLauncher(%v) match = %q, expected %q", tc.args, match, tc.expectMatch)
			}
		})
	}
}