package libraryrequirements

import (
	"os"
	"path/filepath"
	"testing"

	"go.uber.org/zap"

	"github.com/google/uuid"

	"github.com/hashicorp/go-version"
	"github.com/stretchr/testify/assert"
)

func Test_ParseRequirements_Errors(t *testing.T) {
	data := []struct {
		name string
		json string
	}{
		{
			name: "truncated",
			json: `{"version": 1,`,
		},
		{
			name: "missing fields",
			json: `{"version": 1, "something": }`,
		},
		{
			name: "Incorrect version type",
			json: `{"version": "1" }`,
		},
		{
			name: "Empty string",
			json: "",
		},
		{
			name: "Empty JSON",
			json: "{}",
		},
		{
			name: "SchemaVersionVersion too high",
			json: `{"version": 2}`,
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			utf8Encoded := []byte(d.json)
			res, err := ParseRequirements(utf8Encoded)

			assert.NotNil(t, err)
			assert.Nil(t, res)
		})
	}
}

func Test_ParseRequirements_Success(t *testing.T) {
	glibc217, _ := version.NewVersion("2.17.0")
	musl122, _ := version.NewVersion("1.2.2")
	glibc223, _ := version.NewVersion("2.23")

	data := []struct {
		name string
		json string
		res  Requirements
	}{
		{
			name: "empty",
			json: `{"version": 1}`,
			res:  Requirements{SchemaVersion: 1},
		},
		{
			name: "Host Windows X64 supported",
			json: `{ "version": 1, "host": { "windows": { "x64": { "supported":  true} } } }`,
			res: Requirements{
				SchemaVersion: 1,
				Host:          Host{Windows: WindowsHost{X64: ArchSupport{IsSupported: true}}},
				DenyList:      nil,
			},
		},
		{
			name: "Host Windows And macOS supported",
			json: `{ "version": 1, "host": { "windows": { "x64": { "supported":  true} }, "macos": { "arm64": { "supported":  true} } } }`,
			res: Requirements{
				SchemaVersion: 1,
				Host: Host{
					Windows: WindowsHost{X64: ArchSupport{IsSupported: true}},
					MacOs:   MacOsHost{Arm64: ArchSupport{IsSupported: true}},
				},
				DenyList: nil,
			},
		},
		{
			name: "Host linux no minimum glibc",
			json: `{ "version": 1, "host": { "linux": { "x64": { "supported":  true, "glibc": { "supported": true, "min": null } } } } }`,
			res: Requirements{
				SchemaVersion: 1,
				Host:          Host{Linux: LinuxHost{X64: LinuxArchSupport{IsSupported: true, Glibc: NativeDependency{IsSupported: true}}}},
				DenyList:      nil,
			},
		},
		{
			name: "All hosts supported, empty denylist",
			json: `{
  "version": 1,
  "deny": [],
  "host": {
    "windows": {
      "x64": { "supported": true },
      "x86": { "supported": true },
      "arm64": { "supported": true }
    },
    "linux": {
      "x64": {
        "supported": true,
        "glibc": { "supported": true },
        "musl": { "supported": true }
      },
      "x86": {
        "supported": true,
        "glibc": { "supported": true },
        "musl": { "supported": true }
      },
      "arm64": {
        "supported": true,
        "glibc": { "supported": true },
        "musl": { "supported": true }
      }
    },
    "macos": {
      "x64": { "supported": true },
      "arm64": { "supported": true }
    }
  }
}`,
			res: Requirements{
				SchemaVersion: 1,
				Host: Host{
					Windows: WindowsHost{
						X64:   ArchSupport{IsSupported: true},
						X86:   ArchSupport{IsSupported: true},
						Arm64: ArchSupport{IsSupported: true},
					},
					Linux: LinuxHost{
						X64: LinuxArchSupport{
							IsSupported: true,
							Glibc:       NativeDependency{IsSupported: true},
							Musl:        NativeDependency{IsSupported: true},
						},
						X86: LinuxArchSupport{
							IsSupported: true,
							Glibc:       NativeDependency{IsSupported: true},
							Musl:        NativeDependency{IsSupported: true},
						},
						Arm64: LinuxArchSupport{
							IsSupported: true,
							Glibc:       NativeDependency{IsSupported: true},
							Musl:        NativeDependency{IsSupported: true},
						},
					},
					MacOs: MacOsHost{
						X64:   ArchSupport{IsSupported: true},
						Arm64: ArchSupport{IsSupported: true},
					},
				},
				DenyList: []DenyList{},
			},
		},
		{
			name: "Full example",
			json: `{
  "version": 1,
  "host": {
    "windows": {
      "x64": { "supported": true },
      "x86": { "supported": false },
      "arm64": { "supported": false }
    },
    "linux": {
      "x64": {
		"supported": true,
        "glibc": {
	  	  "supported": true,
          "description": "From centOS 7",
          "min": "2.17.0"
        },
        "musl": {
		  "supported": true,
          "description": "From alpine 2.14",
          "min": "1.2.2"
        }
      },
      "arm64": {
		"supported": true,
        "glibc": {
	      "supported": true,
          "description": "From debian buster",
          "min": "2.23"
        },
        "musl": { "supported": false }
      }
    },
    "macos": null
  },
  "deny" : [{
    "id": "sqlserver",
    "description": "Ignore SqlServer on all platforms, when variables are set",
    "os": null,
    "cmds":["**/sqlserver"],
    "args":[],
    "envars":{
      "SOMEVARIABLE": null,
      "SOMEOTHERVARIABLE": "1"
    }
  },{
    "id": "sqlserver_windows",
    "description": "Ignore SqlServer on Windows",
    "os": "windows",
    "cmds":["**/MsDtsSrvr.exe"],
    "args":[],
    "envars":{
      "SOMEVARIABLE": "1"
    }
  },{
    "id": "run",
    "description": "Block command that includes --run anywhere in the arguments",
    "os": null,
    "cmds":[],
    "args":[{
      "args": ["--run"],
       "position": null
     }],
    "envars": null
  }, {
    "id": "require_ddtrace",
    "description": "Block command that includes --require ddtrace in the arguments",
    "os": null,
    "cmds":[],
    "args":[{
      "args": ["--require", "ddtrace"],
       "position": null
     }],
    "envars": null
  }, {
    "id": "new",
    "description": "Block command where the first argument is 'new' ",
    "os": null,
    "cmds":[],
    "args": [{
      "args": ["new"],
      "position": 0
    }],
    "envars": null
  }, {
    "id": "exec_csc",
    "description": "Block command that includes exec *.csc in positions 1 and 2",
    "os": null,
    "cmds":[],
    "args":[{
      "args": ["exec", "*.csc"],
       "position": 1
     }],
    "envars": null

  }]
}`,
			res: Requirements{
				SchemaVersion: 1,
				Host: Host{
					Windows: WindowsHost{
						X64:   ArchSupport{IsSupported: true},
						X86:   ArchSupport{IsSupported: false},
						Arm64: ArchSupport{IsSupported: false},
					},
					MacOs: MacOsHost{Arm64: ArchSupport{IsSupported: false}},
					Linux: LinuxHost{
						X64: LinuxArchSupport{
							IsSupported: true,
							Glibc: NativeDependency{
								IsSupported:            true,
								RequiredMinimumVersion: &RequiredVersion{*glibc217},
							},
							Musl: NativeDependency{
								IsSupported:            true,
								RequiredMinimumVersion: &RequiredVersion{*musl122},
							},
						},
						Arm64: LinuxArchSupport{
							IsSupported: true,
							Glibc: NativeDependency{
								IsSupported:            true,
								RequiredMinimumVersion: &RequiredVersion{*glibc223},
							},
							Musl: NativeDependency{
								IsSupported:            false,
								RequiredMinimumVersion: nil,
							},
						},
						X86: LinuxArchSupport{IsSupported: false},
					},
				},
				DenyList: []DenyList{
					{
						Id:            "sqlserver",
						OS:            nil,
						Commands:      []string{"**/sqlserver"},
						ArgumentLists: []ArgumentList{},
						EnvVars: map[string]string{
							"SOMEVARIABLE":      "",
							"SOMEOTHERVARIABLE": "1",
						},
					}, {
						Id:            "sqlserver_windows",
						OS:            &[]string{"windows"}[0],
						Commands:      []string{"**/MsDtsSrvr.exe"},
						ArgumentLists: []ArgumentList{},
						EnvVars: map[string]string{
							"SOMEVARIABLE": "1",
						},
					}, {
						Id:            "run",
						OS:            nil,
						Commands:      []string{},
						ArgumentLists: []ArgumentList{{Arguments: []string{"--run"}}},
						EnvVars:       nil,
					}, {
						Id:            "require_ddtrace",
						OS:            nil,
						Commands:      []string{},
						ArgumentLists: []ArgumentList{{Arguments: []string{"--require", "ddtrace"}}},
						EnvVars:       nil,
					}, {
						Id:       "new",
						OS:       nil,
						Commands: []string{},
						ArgumentLists: []ArgumentList{{
							Arguments: []string{"new"},
							Position:  &[]int{0}[0],
						}},
						EnvVars: nil,
					}, {
						Id:       "exec_csc",
						OS:       nil,
						Commands: []string{},
						ArgumentLists: []ArgumentList{{
							Arguments: []string{"exec", "*.csc"},
							Position:  &[]int{1}[0],
						}},
						EnvVars: nil,
					},
				},
			},
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			utf8Encoded := []byte(d.json)
			res, err := ParseRequirements(utf8Encoded)

			assert.Nil(t, err)
			assert.Equal(t, d.res, *res)
		})
	}
}

func Test_ParseRequirementsForInstallationLocation_Missing(t *testing.T) {
	installDir := filepath.Join(os.TempDir(), uuid.New().String())
	jsonPath := filepath.Join(installDir, "requirements.json")
	_ = os.Remove(jsonPath)
	logger := zap.NewNop()

	deny := ParseRequirementsForInstallationLocation(installDir, logger)
	assert.Nil(t, deny)
}

func Test_ParseRequirementsForInstallationLocation(t *testing.T) {
	logger := zap.NewNop()
	data := []struct {
		name     string
		contents string
		res      *Requirements
	}{
		{
			name:     "empty",
			contents: "",
			res:      nil,
		},
		{
			name:     "invalid_json",
			contents: `{"version":`,
			res:      nil,
		},
		{
			name:     "valid",
			contents: `{"version": 1}`,
			res:      &Requirements{SchemaVersion: 1},
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			installDir := filepath.Join(os.TempDir(), uuid.New().String())
			err := os.MkdirAll(installDir, 0777)
			assert.Nil(t, err)
			jsonPath := filepath.Join(installDir, "requirements.json")
			contents := []byte(d.contents)
			err = os.WriteFile(jsonPath, contents, 0644)
			assert.Nil(t, err)

			deny := ParseRequirementsForInstallationLocation(installDir, logger)
			assert.Equal(t, d.res, deny)
		})
	}
}

func Test_isSupported(t *testing.T) {
	v2170, _ := version.NewVersion("2.17.0")
	v122, _ := version.NewVersion("1.2.2")
	v223, _ := version.NewVersion("2.23")

	data := []struct {
		name        string
		libc        LibC
		archSupport LinuxArchSupport
		res         bool
	}{
		{
			name:        "Not supported",
			libc:        LibC("glibc:2.22"),
			archSupport: LinuxArchSupport{},
			res:         false,
		},
		{
			name: "Not supported glibc version",
			libc: LibC("glibc:2.22"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Musl:        NativeDependency{true, &RequiredVersion{Version: *v122}},
			},
			res: false,
		},
		{
			name: "Not supported musl version",
			libc: LibC("musl:2.22"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Glibc:       NativeDependency{true, &RequiredVersion{Version: *v122}},
			},
			res: false,
		},
		{
			name: "Supported musl version, but top-level not supported",
			libc: LibC("musl:2.22"),
			archSupport: LinuxArchSupport{
				IsSupported: false,
				Glibc:       NativeDependency{true, &RequiredVersion{Version: *v122}},
			},
			res: false,
		},
		{
			name: "glibc greater than required, 2 part",
			libc: LibC("glibc:2.24"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Glibc:       NativeDependency{true, &RequiredVersion{Version: *v223}},
			},
			res: true,
		},
		{
			name: "glibc greater than required, 3 part",
			libc: LibC("glibc:2.18"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Glibc:       NativeDependency{true, &RequiredVersion{Version: *v2170}},
			},
			res: true,
		},
		{
			name: "glibc same as required, 2 part",
			libc: LibC("glibc:2.23"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Glibc:       NativeDependency{true, &RequiredVersion{Version: *v223}},
			},
			res: true,
		},
		{
			name: "glibc same as required, 3 part",
			libc: LibC("glibc:2.17"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Glibc:       NativeDependency{true, &RequiredVersion{Version: *v2170}},
			},
			res: true,
		},
		{
			name: "glibc lower than required, 2 part",
			libc: LibC("glibc:2.16"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Glibc:       NativeDependency{true, &RequiredVersion{Version: *v2170}},
			},
			res: false,
		},
		{
			name: "glibc lower than required, 3 part",
			libc: LibC("glibc:2.22"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Glibc:       NativeDependency{true, &RequiredVersion{Version: *v223}},
			},
			res: false,
		},
		{
			name: "glibc no min",
			libc: LibC("glibc:2.22"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Glibc:       NativeDependency{true, nil},
			},
			res: true,
		},
		{
			name: "musl greater than required, 2 part",
			libc: LibC("musl:2.24"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Musl:        NativeDependency{true, &RequiredVersion{Version: *v223}},
			},
			res: true,
		},
		{
			name: "musl greater than required, 3 part",
			libc: LibC("musl:2.18"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Musl:        NativeDependency{true, &RequiredVersion{Version: *v2170}},
			},
			res: true,
		},
		{
			name: "musl same as required, 2 part",
			libc: LibC("musl:2.23"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Musl:        NativeDependency{true, &RequiredVersion{Version: *v223}},
			},
			res: true,
		},
		{
			name: "musl same as required, 3 part",
			libc: LibC("musl:2.17"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Musl:        NativeDependency{true, &RequiredVersion{Version: *v2170}},
			},
			res: true,
		},
		{
			name: "musl lower than required, 2 part",
			libc: LibC("musl:2.16"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Musl:        NativeDependency{true, &RequiredVersion{Version: *v2170}},
			},
			res: false,
		},
		{
			name: "musl lower than required, 3 part",
			libc: LibC("musl:2.22"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Musl:        NativeDependency{true, &RequiredVersion{Version: *v223}},
			},
			res: false,
		},
		{
			name: "musl no min",
			libc: LibC("musl:2.22"),
			archSupport: LinuxArchSupport{
				IsSupported: true,
				Musl:        NativeDependency{true, nil},
			},
			res: true,
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			res := d.archSupport.isSupported(d.libc)
			assert.Equal(t, d.res, res)
		})
	}
}

func Test_SupportedHost_DefaultUnsupported(t *testing.T) {
	archValues := []string{"386", "amd64", "amd64p32", "arm", "arm64", "arm64be", "armbe", "loong64", "mips", "mips64", "mips64le", "mips64p32", "mips64p32le", "mipsle", "ppc", "ppc64", "ppc64le", "riscv", "riscv64", "s390", "s390x", "sparc", "sparc64", "wasm"}
	osValues := []string{"aix", "android", "darwin", "dragonfly", "freebsd", "illumos", "ios", "js", "linux", "netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows"}

	for _, arch := range archValues {
		for _, os := range osValues {
			t.Run(os+"/"+arch, func(t *testing.T) {
				lib := Requirements{}
				info := OsInfo{
					OS:   os,
					Arch: arch,
					Libc: LibC("glibc:2.17"),
				}
				res := lib.SupportedHost(info)

				assert.False(t, res)
			})
		}
	}
}

func Test_SupportedHost(t *testing.T) {
	data := []struct {
		name string
		os   string
		arch string
		lib  Requirements
		res  bool
	}{
		{
			name: "Windows x64",
			os:   "windows",
			arch: "amd64",
			lib:  Requirements{Host: Host{Windows: WindowsHost{X64: ArchSupport{IsSupported: true}}}},
		},
		{
			name: "Windows x86",
			os:   "windows",
			arch: "386",
			lib:  Requirements{Host: Host{Windows: WindowsHost{X86: ArchSupport{IsSupported: true}}}},
		},
		{
			name: "Windows arm6",
			os:   "windows",
			arch: "arm64",
			lib:  Requirements{Host: Host{Windows: WindowsHost{Arm64: ArchSupport{IsSupported: true}}}},
		},
		{
			name: "MacOS x64",
			os:   "darwin",
			arch: "x64",
			lib:  Requirements{Host: Host{MacOs: MacOsHost{X64: ArchSupport{IsSupported: true}}}},
		},
		{
			name: "MacOS arm64",
			os:   "darwin",
			arch: "arm64",
			lib:  Requirements{Host: Host{MacOs: MacOsHost{Arm64: ArchSupport{IsSupported: true}}}},
		},
		{
			name: "Linux x64",
			os:   "linux",
			arch: "amd64",
			lib:  Requirements{Host: Host{Linux: LinuxHost{X64: LinuxArchSupport{IsSupported: true, Glibc: NativeDependency{IsSupported: true}}}}},
		},
		{
			name: "Linux x86",
			os:   "linux",
			arch: "386",
			lib:  Requirements{Host: Host{Linux: LinuxHost{X86: LinuxArchSupport{IsSupported: true, Glibc: NativeDependency{IsSupported: true}}}}},
		},
		{
			name: "Linux arm64",
			os:   "linux",
			arch: "arm64",
			lib:  Requirements{Host: Host{Linux: LinuxHost{Arm64: LinuxArchSupport{IsSupported: true, Glibc: NativeDependency{IsSupported: true}}}}},
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			archValues := []string{"386", "amd64", "amd64p32", "arm", "arm64", "arm64be", "armbe", "loong64", "mips", "mips64", "mips64le", "mips64p32", "mips64p32le", "mipsle", "ppc", "ppc64", "ppc64le", "riscv", "riscv64", "s390", "s390x", "sparc", "sparc64", "wasm"}
			osValues := []string{"aix", "android", "darwin", "dragonfly", "freebsd", "illumos", "ios", "js", "linux", "netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows"}

			for _, arch := range archValues {
				for _, os := range osValues {
					info := OsInfo{
						OS:   os,
						Arch: arch,
						Libc: LibC("glibc:2.17"),
					}

					if arch == d.arch && os == d.os {
						// supported
						res := d.lib.SupportedHost(info)
						assert.True(t, res)
						continue
					} else {
						// not supported
						res := Requirements{}.SupportedHost(info)
						assert.False(t, res)
					}
				}
			}
		})
	}
}

func Test_wildcardMatch(t *testing.T) {
	data := []struct {
		pattern       string
		str           string
		caseSensitive bool
		res           bool
	}{
		{"", "", true, true},
		{"*", "", true, true},
		{"?", "", true, false},
		{"", "a", true, false},
		{"abc", "abc", true, true},
		{"abc", "ac", true, false},
		{"abc", "abd", true, false},
		{"ab?", "abd", true, true},
		{"ab?", "ab", true, false},
		{"a?c", "abc", true, true},
		{"a?c", "aéc", true, true},
		{"a*c", "abc", true, true},
		{"a*c", "aéc", true, true},
		{"a*c", "abcbc", true, true},
		{"a*c", "abcbd", true, false},
		{"a*b??c", "ajcbjcklbjic", true, true},
		{"a*b??c", "ajcbjcklbjimc", true, false},
		{"a*b*c", "ajkembbcldkcedc", true, true},
		{"*bbc*", "ajkembbcldkcedc", true, true},
		{"*cedc", "ajkembbcldkcedc", true, true},
		{"aBc", "abc", false, true},
		{"aBc", "abc", true, false},
		{"a?c", "abC", false, true},
		{"a?c", "aéC", false, true},
		{"a?c", "abC", true, false},
		{"a*c", "aBc", false, true},
		{"a*c", "aBc", true, true},
		{"a*c", "ABCBC", false, true},
		{"a*c", "ABCBC", true, false},
		{`a\*c`, "abc", true, false},
		{`a\*c`, "a*c", true, true},
		{`a\**`, "abc", true, false},
		{`a\**`, "ab*d", true, false},
		{`a\**`, "a*cd", true, true},
		{`a\?c`, "abc", true, false},
		{`a\?c`, "a?c", true, true},
		{`a\??`, "a?c", true, true},
		{`a\??`, "abc", true, false},
		{`a\\c`, "abc", true, false},
		{`a\\c`, `a\c`, true, true},
		{`a\`, `a\`, true, false}, // invalid pattern
		{`a\\`, `a\`, true, true},
		{"123abc", "123ABC", true, false},
		{"123abc", "123ABC", false, true},
		{"αβδ", "ΑΒΔ", true, false},
		{"αβδ", "ΑΒΔ", false, true},
		{"α?δ", "ΑΒΔ", false, true},
		{"*δ", "ΑΒΔ", false, true},
		{"α*", "ΑΒΔ", false, true},
		{"aaaaa", "a", true, false},
	}

	for _, d := range data {
		t.Run(d.pattern+"/"+d.str, func(t *testing.T) {
			res := wildcardMatch(d.pattern, d.str, d.caseSensitive)
			assert.Equal(t, d.res, res)
		})
	}
}

func Test_isCommandMatch(t *testing.T) {
	data := []struct {
		name     string
		filename string
		cmds     []string
		res      bool
	}{
		{"Null commands", "/path/to/exe", nil, true},
		{"Empty commands", "/path/to/exe", []string{}, true},
		{"Matching command", "/path/to/exe", []string{"/path/to/exe"}, true},
		{"Unmatched command", "/path/to/exe", []string{"/some/other/path"}, false},
		{"Matching Wildcard", "/path/to/exe", []string{"/path/*/exe"}, true},
		{"Matching Wildcard Multi", "/path/to/my/special/exe", []string{"/path/*/my/*/exe"}, true},
		{"Unmatched Wildcard", "/path/to/exe", []string{"/some/path/*/exe"}, false},
		{"Matching Doublestar", "/path/to/exe", []string{"**/exe"}, true},
		{"Unmatched Doublestar", "/path/to/exe", []string{"**/something"}, false},
		{"Mixed match and unmatch", "/path/to/exe", []string{"**/exe", "/something/*"}, true},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			res := isCommandMatch(d.filename, d.cmds)
			assert.Equal(t, d.res, res)
		})
	}
}

func Test_isEnvMatch(t *testing.T) {
	data := []struct {
		name          string
		env           []string
		required      map[string]string
		caseSensitive bool
		res           bool
	}{
		{
			name:          "Null requirements",
			env:           []string{},
			required:      nil,
			caseSensitive: true,
			res:           true,
		},
		{
			name:          "Empty requirements",
			env:           []string{},
			required:      map[string]string{},
			caseSensitive: true,
			res:           true,
		},
		{
			name:          "Null env with requirement",
			env:           nil,
			required:      map[string]string{"SOMEVARIABLE": ""},
			caseSensitive: true,
			res:           false,
		},
		{
			name:          "Unmatched, empty key (case sensitive)",
			env:           []string{"="},
			required:      map[string]string{"SOME_OTHER_VARIABLE": ""},
			caseSensitive: true,
			res:           false,
		},
		{
			name:          "Unmatched (case insensitive)",
			env:           []string{"="},
			required:      map[string]string{"SOME_OTHER_VARIABLE": ""},
			caseSensitive: false,
			res:           false,
		},
		{
			name:          "Unmatched (case sensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"SOME_OTHER_VARIABLE": ""},
			caseSensitive: true,
			res:           false,
		},
		{
			name:          "Unmatched (case insensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"SOME_OTHER_VARIABLE": ""},
			caseSensitive: false,
			res:           false,
		},
		{
			name:          "Unmatched glob (case sensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"SOME_?_VARIABLE": ""},
			caseSensitive: true,
			res:           false,
		},
		{
			name:          "Unmatched (case insensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"_VARIABLE": ""},
			caseSensitive: false,
			res:           false,
		},
		{
			name:          "Matching (case sensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"SOME_VARIABLE": ""},
			caseSensitive: true,
			res:           true,
		},
		{
			name:          "Matching (case insensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"SOME_VARIABLE": ""},
			caseSensitive: false,
			res:           true,
		},
		{
			name:          "Mismatched case (case sensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"some_variable": ""},
			caseSensitive: true,
			res:           false,
		},
		{
			name:          "Mismatched case (case insensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"some_variable": ""},
			caseSensitive: false,
			res:           true,
		},
		{
			name:          "Matched glob (case sensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"SOME_*": ""},
			caseSensitive: true,
			res:           true,
		},
		{
			name:          "Matched glob (case insensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"SOME_*": ""},
			caseSensitive: false,
			res:           true,
		},
		{
			name:          "Mismatched case glob (case sensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"some_*": ""},
			caseSensitive: true,
			res:           false,
		},
		{
			name:          "Mismatched case glob (case insensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"some_*": ""},
			caseSensitive: false,
			res:           true,
		},
		{
			name:          "Matched, no value (case sensitive)",
			env:           []string{"SOME_VARIABLE="},
			required:      map[string]string{"SOME_VARIABLE": ""},
			caseSensitive: true,
			res:           true,
		},
		{
			name:          "Matched, no value (case insensitive)",
			env:           []string{"SOME_VARIABLE="},
			required:      map[string]string{"SOME_VARIABLE": ""},
			caseSensitive: false,
			res:           true,
		},
		{
			name:          "Matched glob, no value (case sensitive)",
			env:           []string{"SOME_VARIABLE="},
			required:      map[string]string{"SOME_*": ""},
			caseSensitive: true,
			res:           true,
		},
		{
			name:          "Matched glob, no value (case insensitive)",
			env:           []string{"SOME_VARIABLE="},
			required:      map[string]string{"SOME_*": ""},
			caseSensitive: false,
			res:           true,
		},
		{
			name:          "Unmatched value, no value (case sensitive)",
			env:           []string{"SOME_VARIABLE="},
			required:      map[string]string{"SOME_VARIABLE": "1"},
			caseSensitive: true,
			res:           false,
		},
		{
			name:          "Unmatched value, no value (case insensitive)",
			env:           []string{"SOME_VARIABLE="},
			required:      map[string]string{"SOME_VARIABLE": "1"},
			caseSensitive: false,
			res:           false,
		},
		{
			name:          "Unmatched value glob, no value (case sensitive)",
			env:           []string{"SOME_VARIABLE="},
			required:      map[string]string{"SOME_*": "1"},
			caseSensitive: true,
			res:           false,
		},
		{
			name:          "Unmatched value glob, no value (case insensitive)",
			env:           []string{"SOME_VARIABLE="},
			required:      map[string]string{"SOME_*": "1"},
			caseSensitive: false,
			res:           false,
		},
		{
			name:          "Unmatched value, substring (case sensitive)",
			env:           []string{"SOME_VARIABLE=11"},
			required:      map[string]string{"SOME_VARIABLE": "1"},
			caseSensitive: true,
			res:           false,
		},
		{
			name:          "Unmatched value, substring (case insensitive)",
			env:           []string{"SOME_VARIABLE=11"},
			required:      map[string]string{"SOME_VARIABLE": "1"},
			caseSensitive: false,
			res:           false,
		},
		{
			name:          "Unmatched value glob, substring (case sensitive)",
			env:           []string{"SOME_VARIABLE=11"},
			required:      map[string]string{"SOME_*": "1"},
			caseSensitive: true,
			res:           false,
		},
		{
			name:          "Unmatched value glob, substring (case insensitive)",
			env:           []string{"SOME_VARIABLE=11"},
			required:      map[string]string{"SOME_*": "1"},
			caseSensitive: false,
			res:           false,
		},
		{
			name:          "Matched value (case sensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"SOME_VARIABLE": "1"},
			caseSensitive: true,
			res:           true,
		},
		{
			name:          "Matched value (case insensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"SOME_VARIABLE": "1"},
			caseSensitive: false,
			res:           true,
		},
		{
			name:          "Matched value glob (case sensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"SOME_*": "1"},
			caseSensitive: true,
			res:           true,
		},
		{
			name:          "Matched value glob (case insensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"SOME_*": "1"},
			caseSensitive: false,
			res:           true,
		},
		{
			name:          "Matched multiple to single, glob (case insensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"SOME_*": "1", "SOME_VARIABLE": "1"},
			caseSensitive: false,
			res:           true,
		},
		{
			name:          "Matched multiple to multiple, glob (case insensitive)",
			env:           []string{"SOME_VARIABLE=1", "OTHER_VARIABLE=true"},
			required:      map[string]string{"SOME_*": "1", "OTHER_VARIABLE": ""},
			caseSensitive: false,
			res:           true,
		},
		{
			name:          "Matched multiple to single, glob (case insensitive)",
			env:           []string{"SOME_VARIABLE=1"},
			required:      map[string]string{"SOME_*": "1", "SOME_VARIABLE": "1"},
			caseSensitive: false,
			res:           true,
		},
		{
			name:          "Matched multiple to multiple (case insensitive)",
			env:           []string{"SOME_VARIABLE=1", "OTHER_VARIABLE=true", "ANOTHER_VARIABLE=0"},
			required:      map[string]string{"SOME_VARIABLE": "", "OTHER_VARIABLE": "true"},
			caseSensitive: false,
			res:           true,
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			res := isEnvMatch(d.env, d.required, d.caseSensitive)
			assert.Equal(t, d.res, res)
		})
	}
}

func Test_isArgsMatch(t *testing.T) {
	data := []struct {
		name     string
		args     []string
		required []ArgumentList
		res      bool
	}{
		{
			name:     "Null requirements",
			args:     []string{},
			required: nil,
			res:      true,
		},
		{
			name:     "Empty requirements",
			args:     []string{},
			required: []ArgumentList{},
			res:      true,
		},
		{
			name:     "Missing Arguments",
			args:     []string{},
			required: []ArgumentList{{Arguments: nil}},
			res:      false,
		},
		{
			name:     "Null args with requirement",
			args:     nil,
			required: []ArgumentList{{Arguments: []string{"--run"}}},
			res:      false,
		},
		{
			name:     "Unmatched, empty arg",
			args:     []string{""},
			required: []ArgumentList{{Arguments: []string{"--run"}}},
			res:      false,
		},
		{
			name:     "Unmatched",
			args:     []string{"-flag"},
			required: []ArgumentList{{Arguments: []string{"--run"}}},
			res:      false,
		},
		{
			name:     "Unmatched glob",
			args:     []string{"test"},
			required: []ArgumentList{{Arguments: []string{"--run*"}}},
			res:      false,
		},
		{
			name:     "Matching, single arg (any position)",
			args:     []string{"--run"},
			required: []ArgumentList{{Arguments: []string{"--run"}}},
			res:      true,
		},
		{
			name:     "Matching, single arg (any position) 2",
			args:     []string{"test", "--run"},
			required: []ArgumentList{{Arguments: []string{"--run"}}},
			res:      true,
		},
		{
			name:     "Matching, single arg (any position) 3",
			args:     []string{"test", "--run", "flag"},
			required: []ArgumentList{{Arguments: []string{"--run"}}},
			res:      true,
		},
		{
			name:     "Matching, single arg, glob (any position) 3",
			args:     []string{"test", "/something/csc.dll", "flag"},
			required: []ArgumentList{{Arguments: []string{"*csc.dll"}}},
			res:      true,
		},
		{
			name:     "Unmatched, two args (any position)",
			args:     []string{"--require", "competitor"},
			required: []ArgumentList{{Arguments: []string{"--require", "dd-trace"}}},
			res:      false,
		},
		{
			name:     "Matching, two args (any position)",
			args:     []string{"--require", "dd-trace"},
			required: []ArgumentList{{Arguments: []string{"--require", "dd-trace"}}},
			res:      true,
		},
		{
			name:     "Matching, two args (any position) 2",
			args:     []string{"test", "--require", "dd-trace"},
			required: []ArgumentList{{Arguments: []string{"--require", "dd-trace"}}},
			res:      true,
		},
		{
			name:     "Matching, two args (any position) 3",
			args:     []string{"test", "--require", "dd-trace", "--run"},
			required: []ArgumentList{{Arguments: []string{"--require", "dd-trace"}}},
			res:      true,
		},
		{
			name:     "Matching, two args, glob (any position)",
			args:     []string{"test", "--require", "dd-trace", "--run"},
			required: []ArgumentList{{Arguments: []string{"--require", "*"}}},
			res:      true,
		},
		{
			name:     "Unmatched, wrong case  (any position)",
			args:     []string{"test", "--require", "DD-TRACE", "--run"},
			required: []ArgumentList{{Arguments: []string{"--require", "dd-trace"}}},
			res:      false,
		},
		{
			name:     "Unmatched, single arg (fixed position)",
			args:     []string{"test", "--run", "flag"},
			required: []ArgumentList{{Arguments: []string{"--run"}, Position: &[]int{0}[0]}},
			res:      false,
		},
		{
			name:     "Unmatched, single arg (negative position)",
			args:     []string{"test", "--run", "flag"},
			required: []ArgumentList{{Arguments: []string{"--run"}, Position: &[]int{-1}[0]}},
			res:      false,
		},
		{
			name:     "Matched, single arg (fixed position)",
			args:     []string{"test", "--run", "flag"},
			required: []ArgumentList{{Arguments: []string{"--run"}, Position: &[]int{1}[0]}},
			res:      true,
		},
		{
			name:     "Unmatched, single arg (negative position)",
			args:     []string{"test", "--run", "flag"},
			required: []ArgumentList{{Arguments: []string{"--run"}, Position: &[]int{-2}[0]}},
			res:      true,
		},
		{
			name:     "Matching, two args (fixed position)",
			args:     []string{"test", "--require", "dd-trace", "--run"},
			required: []ArgumentList{{Arguments: []string{"--require", "dd?trace"}, Position: &[]int{1}[0]}},
			res:      true,
		},
		{
			name:     "Matching, two args (negative position)",
			args:     []string{"test", "--require", "dd-trace", "--run"},
			required: []ArgumentList{{Arguments: []string{"--require", "dd?trace"}, Position: &[]int{-3}[0]}},
			res:      true,
		},
		{
			name:     "Unmatched, single arg, out of bounds (fixed position)",
			args:     []string{"test", "--run", "flag"},
			required: []ArgumentList{{Arguments: []string{"--run"}, Position: &[]int{3}[0]}},
			res:      false,
		},
		{
			name:     "Unmatched, single arg, out of bounds (negative position)",
			args:     []string{"test", "--run", "flag"},
			required: []ArgumentList{{Arguments: []string{"--run"}, Position: &[]int{-4}[0]}},
			res:      false,
		},
		{
			name:     "Unmatched, two args, out of bounds (fixed position)",
			args:     []string{"test", "--require", "dd-trace", "--run"},
			required: []ArgumentList{{Arguments: []string{"--require", "dd?trace"}, Position: &[]int{3}[0]}},
			res:      false,
		},
		{
			name:     "Unmatched, two args, out of bounds (fixed position) 2",
			args:     []string{"test", "--require", "dd-trace", "--run"},
			required: []ArgumentList{{Arguments: []string{"--require", "dd?trace"}, Position: &[]int{4}[0]}},
			res:      false,
		},
		{
			name:     "Unmatched, two args, out of bounds (negative position)",
			args:     []string{"test", "--require", "dd-trace", "--run"},
			required: []ArgumentList{{Arguments: []string{"--require", "dd?trace"}, Position: &[]int{-1}[0]}},
			res:      false,
		},
		{
			name:     "Unmatched, two args, out of bounds (negative position) 2",
			args:     []string{"test", "--require", "dd-trace", "--run"},
			required: []ArgumentList{{Arguments: []string{"--require", "dd?trace"}, Position: &[]int{-6}[0]}},
			res:      false,
		},
		{
			name:     "Unmatched, multiple lists",
			args:     []string{"dotnet", "exec", "xunit"},
			required: []ArgumentList{{Arguments: []string{"run"}}, {Arguments: []string{"--run"}}},
			res:      false,
		},
		{
			name:     "Unmatched, multiple lists, single match",
			args:     []string{"dotnet", "exec", "xunit"},
			required: []ArgumentList{{Arguments: []string{"exec"}}, {Arguments: []string{"test"}}},
			res:      false,
		},
		{
			name:     "Matched, multiple lists, all match",
			args:     []string{"dotnet", "exec", "xunit"},
			required: []ArgumentList{{Arguments: []string{"exec"}}, {Arguments: []string{"xunit"}}},
			res:      true,
		},
		{
			name:     "Unmatched, more required than provided",
			args:     []string{"dotnet", "run"},
			required: []ArgumentList{{Arguments: []string{"exec"}}, {Arguments: []string{"xunit"}}, {Arguments: []string{"run"}}},
			res:      false,
		},
	}

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			res := isArgsMatch(d.args, d.required)
			assert.Equal(t, d.res, res)
		})
	}
}

func Test_IgnoreCommand(t *testing.T) {
	linux := OsInfo{OS: "linux", Arch: "arm64", Libc: LibC("glibc:2.17")}
	windows := OsInfo{OS: "windows", Arch: "amd64"}

	data := []struct {
		name string
		info RequirementArgs
		res  bool
		id   string
	}{
		{
			name: "Not ignored",
			info: RequirementArgs{FileName: "/some/path", Args: []string{}, Envs: []string{}, Os: linux},
			res:  false,
		},
		{
			name: "Sqlserver ignored",
			info: RequirementArgs{FileName: "/path/to/sqlserver", Args: []string{}, Envs: []string{"SOMEVARIABLE=1", "SOMEOTHERVARIABLE=1"}, Os: linux},
			res:  true,
			id:   "sqlserver",
		},
		{
			name: "Sqlserver on linux ignored",
			info: RequirementArgs{FileName: "/path/to/MsDtsSrvr.exe", Args: []string{}, Envs: []string{"SOMEVARIABLE=1"}, Os: linux},
			res:  false,
			id:   "",
		},
		{
			name: "Sqlserver on windows not ignored",
			info: RequirementArgs{FileName: "/path/to/MsDtsSrvr.exe", Args: []string{}, Envs: []string{"SOMEVARIABLE=1"}, Os: windows},
			res:  true,
			id:   "sqlserver_windows",
		},
		{
			name: "--run anywhere ignored",
			info: RequirementArgs{FileName: "/path/to/node", Args: []string{"path/to/node", "some", "--run", "arg"}, Envs: []string{}, Os: linux},
			res:  true,
			id:   "run",
		},
		{
			name: "require_ddtrace ignored",
			info: RequirementArgs{FileName: "/path/to/node", Args: []string{"path/to/node", "myapp.js", "--require", "dd-trace"}, Envs: []string{}, Os: linux},
			res:  true,
			id:   "require_ddtrace",
		},
		{
			name: "dotnet new --list ignored",
			info: RequirementArgs{FileName: "/path/to/dotnet", Args: []string{"path/to/dotnet", "new", "--list"}, Envs: []string{}, Os: linux},
			res:  true,
			id:   "new",
		},
		{
			name: "dotnet exec *.csc ignored",
			info: RequirementArgs{FileName: "/path/to/dotnet", Args: []string{"path/to/dotnet", "exec", "/usr/share/dotnet/sdk/6.0.400/Roslyn/bincore/csc.dll", "--update"}, Envs: []string{}, Os: linux},
			res:  true,
			id:   "exec_csc",
		},
	}

	json := `{
  "version": 1,
  "host": { },
  "deny" : [{
    "id": "sqlserver",
    "description": "Ignore SqlServer on all platforms, when variables are set",
    "os": null,
    "cmds":["**/sqlserver"],
    "args":[],
    "envars":{
      "SOMEVARIABLE": null,
      "SOMEOTHERVARIABLE": "1"
    }
  },{
    "id": "sqlserver_windows",
    "description": "Ignore SqlServer on Windows",
    "os": "windows",
    "cmds":["**/MsDtsSrvr.exe"],
    "args":[],
    "envars":{
      "SOMEVARIABLE": "1"
    }
  },{
    "id": "run",
    "description": "Block command that includes --run anywhere in the arguments",
    "os": null,
    "cmds":[],
    "args":[{
      "args": ["--run"],
       "position": null
     }],
    "envars": null
  }, {
    "id": "require_ddtrace",
    "description": "Block command that includes --require dd-trace in the arguments",
    "os": null,
    "cmds":[],
    "args":[{
      "args": ["--require", "dd-trace"],
       "position": null
     }],
    "envars": null
  }, {
    "id": "new",
    "description": "Block command where the first argument is 'new' ",
    "os": null,
    "cmds":[],
    "args": [{
      "args": ["new"],
      "position": 1
    }],
    "envars": null
  }, {
    "id": "exec_csc",
    "description": "Block command that includes exec *.csc in positions 1 and 2",
    "os": null,
    "cmds":[],
    "args":[{
      "args": ["exec", "*csc.dll"],
       "position": 1
     }],
    "envars": null

  }]
}`
	lib, err := ParseRequirements([]byte(json))
	assert.Nil(t, err)

	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			res, id := lib.IgnoreCommand(d.info)
			assert.Equal(t, d.res, res)
			assert.Equal(t, d.id, id)
		})
	}
}
