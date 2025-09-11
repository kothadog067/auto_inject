//go:build linux

package general

type DenyReason string

const (
	FilenameMatch         DenyReason = "executable filename match"
	WildcardMatch         DenyReason = "executable wilcard match"
	ShellScriptMatch      DenyReason = "shell script argument filename match"
	SystemDirMatch        DenyReason = "executable in system dir"
	SheBangSystemDirMatch DenyReason = "shebang in system dir"
	DeniedDirMatch        DenyReason = "executable in denied dir"
	SparkLauncherMatch    DenyReason = "spark launcher"
)

type DenyInfo struct {
	Deny          bool
	BlockChildren bool
	Reason        DenyReason
	Match         string
}