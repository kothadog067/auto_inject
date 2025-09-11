//go:build linux

package general

import (
	"path/filepath"
	"strings"
)

// Global deny rules - executable names to deny (exact match)
var globalDenyCommands = map[string]bool{
	// AWS/Cloud tools
	"amazon-ssm-agent": true,

	// Package management
	"apt-check":         true,
	"apt-pinvoke":       true,
	"dpkg-status":       true,
	"cnf-update-db":     true,
	"command-not-found": true,

	// Security/monitoring tools
	"chkdirs":    true,
	"chklastlog": true,
	"chkproc":    true,
	"chkutmp":    true,
	"chkwtmp":    true,
	"ifpromisc":  true,

	// Java development tools
	"jar":         true,
	"jarsigner":   true,
	"javac":       true,
	"javadoc":     true,
	"javap":       true,
	"jcmd":        true,
	"jconsole":    true,
	"jdb":         true,
	"jdeprscan":   true,
	"jdeps":       true,
	"jfr":         true,
	"jhsdb":       true,
	"jimage":      true,
	"jinfo":       true,
	"jjs":         true,
	"jks-keystore": true,
	"jlink":       true,
	"jmap":        true,
	"jmod":        true,
	"jpackage":    true,
	"jps":         true,
	"jrunscript":  true,
	"jshell":      true,
	"jstack":      true,
	"jstat":       true,
	"jstatd":      true,
	"keytool":     true,
	"pack200":     true,
	"rmic":        true,
	"rmid":        true,
	"rmiregistry": true,
	"serialver":   true,
	"unpack200":   true,

	// IBM J9 JVM tools
	"ikeycmd": true,
	"ikeyman": true,

	// Oracle tools
	"emctl": true,

	// SELinux
	"semodule": true,

	// Internal tools
	"crashtracker_exe": true,
}

// CheckGlobalDenyCommand checks if an executable name is in the global deny list
func CheckGlobalDenyCommand(executableName string) bool {
	return globalDenyCommands[executableName]
}

// Shell scripts to deny when executed via shell
var globalShellScriptDenyList = map[string]bool{
	// Database tools
	"artemis":        true,
	"cassandra":      true,
	"debug-cql":      true,
	"nodetool":       true,
	"sstableloader":  true,
	"sstablescrub":   true,
	"sstableupgrade": true,
	"sstableutil":    true,
	"sstableverify":  true,

	// Elasticsearch
	"elasticsearch":                         true,
	"elasticsearch-certgen":                 true,
	"elasticsearch-certutil":                true,
	"elasticsearch-cli":                     true,
	"elasticsearch-create-enrollment-token": true,
	"elasticsearch-croneval":                true,
	"elasticsearch-geoip":                   true,
	"elasticsearch-keystore":                true,
	"elasticsearch-migrate":                 true,
	"elasticsearch-node":                    true,
	"elasticsearch-plugin":                  true,
	"elasticsearch-reconfigure-node":        true,
	"elasticsearch-reset-password":          true,
	"elasticsearch-saml-metadata":           true,
	"elasticsearch-setup-passwords":         true,
	"elasticsearch-shard":                   true,
	"elasticsearch-sql-cli":                 true,
	"elasticsearch-syskeygen":               true,
	"elasticsearch-translog":                true,
	"elasticsearch-users":                   true,

	// Kafka
	"connect-distributed.sh":             true,
	"connect-mirror-maker.sh":            true,
	"connect-standalone.sh":              true,
	"kafka-acls.sh":                      true,
	"kafka-broker-api-versions.sh":       true,
	"kafka-client-metrics.sh":            true,
	"kafka-cluster.sh":                   true,
	"kafka-configs.sh":                   true,
	"kafka-console-consumer.sh":          true,
	"kafka-consumer-groups.sh":           true,
	"kafka-consumer-perf-test.sh":        true,
	"kafka-delegation-tokens.sh":         true,
	"kafka-delete-records.sh":            true,
	"kafka-dump-log.sh":                  true,
	"kafka-e2e-latency.sh":               true,
	"kafka-get-offsets.sh":               true,
	"kafka-leader-election.sh":           true,
	"kafka-log-dirs.sh":                  true,
	"kafka-metadata-quorum.sh":           true,
	"kafka-metadata-shell.sh":            true,
	"kafka-mirror-maker.sh":              true,
	"kafka-producer-perf-test.sh":        true,
	"kafka-reassign-partitions.sh":       true,
	"kafka-replica-verification.sh":      true,
	"kafka-run-class.sh":                 true,
	"kafka-streams-application-reset.sh": true,
	"kafka-topics.sh":                    true,
	"kafka-transactions.sh":              true,
	"kafka-verifiable-consumer.sh":       true,
	"kafka-verifiable-producer.sh":       true,
	"trogdor.sh":                         true,

	// Hadoop ecosystem
	"hbase":  true,
	"hdfs":   true,
	"hive":   true,
	"mapred": true,

	// Solr
	"solr": true,

	// ZooKeeper
	"zkCleanup.sh":                    true,
	"zkCli.sh":                        true,
	"zkServer.sh":                     true,
	"zkSnapShotToolkit.sh":            true,
	"zkSnapshotComparer.sh":           true,
	"zkTxnLogToolkit.sh":              true,
	"zookeeper-security-migration.sh": true,
	"zookeeper-shell.sh":              true,

	// Oracle database
	"dbca":      true,
	"dbua":      true,
	"diagsetup": true,
	"emca":      true,
	"invctl":    true,
	"netca":     true,
	"rcc":       true,
	"rconfig":   true,
	"roohctl":   true,
	"srvctl":    true,
	"trcasst":   true,
	"trcsess":   true,

	// LDAP
	"ldifmigrator": true,

	// NetBeans
	"nbexec":   true,
	"netbeans": true,
}

// Directories where executables should be denied
var globalForbiddenDirectories = []string{
	"/opt/datadog-agent",
	"/opt/datadog-packages",
	"/etc/datadog-agent",
}

// System directories for shebang checks
var globalSystemDirectories = map[string]bool{
	"/bin":      true,
	"/sbin":     true,
	"/usr/bin":  true,
	"/usr/sbin": true,
}

// Allowed shebangs in system directories
var globalAllowedSystemShebangs = map[string]bool{
	// Python packages
	"/usr/bin/gunicorn":     true,
	"/usr/bin/flask":        true,
	"/usr/bin/uvicorn":      true,
	"/usr/bin/django-admin": true,
	"/usr/bin/celery":       true,
	"/usr/bin/scrapy":       true,
	// Ruby packages
	"/usr/bin/bundle":        true,
	"/usr/bin/bundler":       true,
	"/usr/bin/puma":          true,
	"/usr/bin/unicorn":       true,
	"/usr/bin/unicorn_rails": true,
	"/usr/bin/rainbows":      true,
	"/usr/bin/thin":          true,
	"/usr/bin/sidekiq":       true,
	"/usr/bin/passenger":     true,
}

// Special argument patterns
var sparkPatterns = []string{
	"org.apache.spark.launcher.Main",
	"com.databricks",
}

var sparkExcludePatterns = []string{
	"DriverDaemon",
}

// CheckShellScriptDeny checks if a shell script name is in the deny list
func CheckShellScriptDeny(scriptName string) bool {
	return globalShellScriptDenyList[scriptName]
}

// CheckForbiddenDirectory checks if executable path is in a forbidden directory
func CheckForbiddenDirectory(executablePath string) (bool, string) {
	dir := filepath.Dir(executablePath)
	for _, forbiddenDir := range globalForbiddenDirectories {
		if strings.HasPrefix(dir, forbiddenDir) {
			return true, forbiddenDir
		}
	}
	return false, ""
}

// IsSystemDirectory checks if a path is in a system directory
func IsSystemDirectory(path string) bool {
	dir := filepath.Dir(path)
	return globalSystemDirectories[dir]
}

// IsAllowedSystemShebang checks if a shebang path is allowed
func IsAllowedSystemShebang(shebangPath string) bool {
	return globalAllowedSystemShebangs[shebangPath]
}

// GetDenyPatterns returns the list of wildcard patterns to deny
func GetDenyPatterns() []string {
	return []string{
		"**/.vscode-server/**",
	}
}

// CheckSparkLauncher checks if arguments contain Spark launcher patterns
func CheckSparkLauncher(args []string) (bool, string) {
	for _, arg := range args {
		for _, pattern := range sparkPatterns {
			if strings.Contains(arg, pattern) {
				// Check if it's excluded
				for _, excludePattern := range sparkExcludePatterns {
					if strings.Contains(arg, excludePattern) {
						return false, ""
					}
				}
				return true, arg
			}
		}
	}
	return false, ""
}

// AddSystemDirectory adds a directory to the system directories (for testing)
func AddSystemDirectory(dir string) {
	globalSystemDirectories[dir] = true
}