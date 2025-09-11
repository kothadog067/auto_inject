//go:build linux

package java

import (
	"testing"
)

func TestCheckIgnoreArgs(t *testing.T) {
	testCases := []struct {
		name        string
		args        []string
		expectIgnore bool
		expectMatch string
	}{
		{
			name:        "Version check",
			args:        []string{"java", "-version"},
			expectIgnore: true,
			expectMatch: "-version",
		},
		{
			name:        "Xshare dump",
			args:        []string{"java", "-Xshare:dump"},
			expectIgnore: true,
			expectMatch: "-Xshare:dump",
		},
		{
			name:        "CA certificates jar",
			args:        []string{"java", "/usr/share/ca-certificates-java/ca-certificates-java.jar"},
			expectIgnore: true,
			expectMatch: "/usr/share/ca-certificates-java/ca-certificates-java.jar",
		},
		{
			name:        "Already instrumented with javaagent",
			args:        []string{"java", "-javaagent:/opt/dd/dd-java-agent.jar", "-jar", "app.jar"},
			expectIgnore: true,
			expectMatch: "-javaagent:/opt/dd/dd-java-agent.jar",
		},
		{
			name:        "Normal application",
			args:        []string{"java", "-jar", "myapp.jar"},
			expectIgnore: false,
			expectMatch: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ignore, match := CheckIgnoreArgs(tc.args)
			if ignore != tc.expectIgnore {
				t.Errorf("CheckIgnoreArgs(%v) ignore = %v, expected %v", tc.args, ignore, tc.expectIgnore)
			}
			if match != tc.expectMatch {
				t.Errorf("CheckIgnoreArgs(%v) match = %q, expected %q", tc.args, match, tc.expectMatch)
			}
		})
	}
}

func TestCheckToolOptions(t *testing.T) {
	testCases := []struct {
		name        string
		envs        []string
		expectIgnore bool
		expectMatch string
	}{
		{
			name:        "JAVA_TOOL_OPTIONS with dd-java-agent",
			envs:        []string{"JAVA_TOOL_OPTIONS=-javaagent:/opt/dd/dd-java-agent.jar"},
			expectIgnore: true,
			expectMatch: "JAVA_TOOL_OPTIONS=-javaagent:/opt/dd/dd-java-agent.jar",
		},
		{
			name:        "_JAVA_OPTIONS with dd-java-agent",
			envs:        []string{"_JAVA_OPTIONS=-javaagent:/path/to/dd-java-agent.jar -Xmx1g"},
			expectIgnore: true,
			expectMatch: "_JAVA_OPTIONS=-javaagent:/path/to/dd-java-agent.jar -Xmx1g",
		},
		{
			name:        "CATALINA_OPTS with dd-java-agent",
			envs:        []string{"CATALINA_OPTS=-javaagent:dd-java-agent.jar -Xms512m"},
			expectIgnore: true,
			expectMatch: "CATALINA_OPTS=-javaagent:dd-java-agent.jar -Xms512m",
		},
		{
			name:        "JAVA_TOOL_OPTIONS without dd-java-agent",
			envs:        []string{"JAVA_TOOL_OPTIONS=-Xmx2g -XX:+UseG1GC"},
			expectIgnore: false,
			expectMatch: "",
		},
		{
			name:        "No relevant environment variables",
			envs:        []string{"PATH=/usr/bin", "HOME=/home/user"},
			expectIgnore: false,
			expectMatch: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ignore, match := CheckToolOptions(tc.envs)
			if ignore != tc.expectIgnore {
				t.Errorf("CheckToolOptions(%v) ignore = %v, expected %v", tc.envs, ignore, tc.expectIgnore)
			}
			if match != tc.expectMatch {
				t.Errorf("CheckToolOptions(%v) match = %q, expected %q", tc.envs, match, tc.expectMatch)
			}
		})
	}
}