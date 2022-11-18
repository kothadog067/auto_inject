package docker

import "testing"

func TestFindOffset(t *testing.T) {
	data := []struct {
		name     string
		args     []string
		expected offsetInfo
	}{
		{
			name:     "no_entrypoint_cmd_array",
			args:     []string{"docker-entrypoint.sh", "nodemon", "index.js"},
			expected: offsetInfo{pos: 1, name: "nodemon"},
		},
		{
			name:     "no_entrypoint_cmd_string",
			args:     []string{"docker-entrypoint.sh", "/bin/sh", "-c", "nodemon index.js"},
			expected: offsetInfo{pos: 3, name: "nodemon", singleString: true},
		},
		{
			name:     "entrypoint_cmd_string",
			args:     []string{"/usr/bin/dumb-init", "--", "/bin/sh", "-c", "nodemon index.js"},
			expected: offsetInfo{pos: 4, name: "nodemon", singleString: true},
		},
		{
			name:     "entrypoint_cmd_string_path",
			args:     []string{"/usr/bin/dumb-init", "--", "/bin/sh", "-c", "/usr/bin/nodemon index.js"},
			expected: offsetInfo{pos: 4, name: "nodemon", singleString: true},
		},
		{
			name:     "entrypoint_cmd_array",
			args:     []string{"/usr/bin/dumb-init", "--", "nodemon", "index.js"},
			expected: offsetInfo{pos: 2, name: "nodemon", singleString: false},
		},
		{
			name:     "entrypoint_cmd_array_path",
			args:     []string{"/usr/bin/dumb-init", "--", "/usr/sbin/nodemon", "index.js"},
			expected: offsetInfo{pos: 2, name: "nodemon", singleString: false},
		},
		{
			name:     "docker_init",
			args:     []string{"/sbin/docker-init", "--", "docker-entrypoint.sh", "nodemon", "index.js"},
			expected: offsetInfo{pos: 3, name: "nodemon", singleString: false},
		},
		{
			name:     "docker_compose_command",
			args:     []string{"/home/apache-tomcat-9.0.63/bin/catalina.sh", "run"},
			expected: offsetInfo{pos: -1},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			output := findOffset(d.args)
			if d.expected != output {
				t.Error(d.expected, output)
			}
		})
	}
}
