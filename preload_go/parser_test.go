package preload_go

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.uber.org/zap"

	"github.com/google/go-cmp/cmp"
)

func TestUSM_FindEnvAndService(t *testing.T) {
	logger := zap.NewNop()
	data := []struct {
		name  string
		u     USMConfigPropsFinder
		pi    ProcessInfo
		props ConfigProps
	}{
		{
			name:  "empty",
			u:     USMConfigPropsFinder{Logger: logger, GenerateDDService: true},
			pi:    ProcessInfo{},
			props: ConfigProps{},
		},
		{
			name: "populated",
			u: USMConfigPropsFinder{
				Logger:            logger,
				Env:               "prod",
				GenerateDDService: true,
			},
			pi: ProcessInfo{
				Envs: []string{"DD_SERVICE=my_service", "DD_VERSION=1.0"},
			},
			props: ConfigProps{
				Env: "prod",
				ServiceProps: ServiceProps{
					DDName:    "my_service",
					ConfigKey: "my_service",
				},
				Version: "1.0",
			},
		},
		{
			name: "populated_env_both",
			u: USMConfigPropsFinder{
				Logger:            logger,
				Env:               "prod",
				GenerateDDService: true,
			},
			pi: ProcessInfo{
				Envs: []string{"DD_ENV=dev", "DD_SERVICE=my_service", "DD_VERSION=1.0"},
			},
			props: ConfigProps{
				Env: "dev",
				ServiceProps: ServiceProps{
					DDName:    "my_service",
					ConfigKey: "my_service",
				},
				Version: "1.0",
			},
		},
		{
			name: "populated_and_cli",
			u: USMConfigPropsFinder{
				Logger:            logger,
				Env:               "prod",
				GenerateDDService: true,
			},
			pi: ProcessInfo{
				FileName: "/usr/bin/sudo",
				Args:     []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
				Envs:     []string{"DD_SERVICE=my_service", "DD_VERSION=1.0"},
			},
			props: ConfigProps{
				Env: "prod",
				ServiceProps: ServiceProps{
					DDName:    "my_service",
					ConfigKey: "my_service",
				}, Version: "1.0",
				ProcessProps: ProcessProps{
					Path: "/usr/bin/sudo",
					Args: []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
				},
			},
		},
		{
			name: "unpopulated_and_cli",
			u: USMConfigPropsFinder{
				Logger:            logger,
				GenerateDDService: true,
			},
			pi: ProcessInfo{
				FileName: "/usr/bin/sudo",
				Args:     []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
			},
			props: ConfigProps{
				ServiceProps: ServiceProps{
					DDName:    "myApp",
					ConfigKey: "myApp",
				},
				ProcessProps: ProcessProps{
					Path: "/usr/bin/sudo",
					Args: []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
				},
				ServiceNameGenerated: true,
			},
		},
		{
			name: "unpopulated_and_cli_no_generate",
			u: USMConfigPropsFinder{
				Logger:            logger,
				GenerateDDService: false,
			},
			pi: ProcessInfo{
				FileName: "/usr/bin/sudo",
				Args:     []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
			},
			props: ConfigProps{
				ServiceProps: ServiceProps{},
				ProcessProps: ProcessProps{
					Path: "/usr/bin/sudo",
					Args: []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
				},
				ServiceNameGenerated: false,
			},
		},
		{
			name: "unpopulated_and_cli_no_generate",
			u: USMConfigPropsFinder{
				Logger:            logger,
				GenerateDDService: false,
			},
			pi: ProcessInfo{
				FileName: "/usr/bin/sudo",
				Args:     []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
			},
			props: ConfigProps{
				ServiceProps: ServiceProps{},
				ProcessProps: ProcessProps{
					Path: "/usr/bin/sudo",
					Args: []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
				},
				ServiceNameGenerated: false,
			},
		},
		{
			name: "service_name_source_set_used",
			u: USMConfigPropsFinder{
				Logger:            logger,
				GenerateDDService: false,
			},
			pi: ProcessInfo{
				FileName:          "/usr/bin/sudo",
				Args:              []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
				Envs:              []string{"MY_NAME=asdf", "DD_VERSION=1.0"},
				ServiceNameSource: "env:MY_NAME",
			},
			props: ConfigProps{
				ServiceProps: ServiceProps{
					DDName:    "asdf",
					ConfigKey: "asdf",
				},
				Version: "1.0",
				ProcessProps: ProcessProps{
					Path: "/usr/bin/sudo",
					Args: []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
				},
				ServiceNameGenerated: false,
			},
		},
		{
			name: "service_name_source_set_dd_service_used",
			u: USMConfigPropsFinder{
				Logger:            logger,
				GenerateDDService: false,
			},
			pi: ProcessInfo{
				FileName:          "/usr/bin/sudo",
				Args:              []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
				Envs:              []string{"DD_SERVICE=my_name", "MY_NAME=asdf", "DD_VERSION=1.0"},
				ServiceNameSource: "env:MY_NAME",
			},
			props: ConfigProps{
				ServiceProps: ServiceProps{
					DDName:    "my_name",
					ConfigKey: "my_name",
				},
				Version: "1.0",
				ProcessProps: ProcessProps{
					Path: "/usr/bin/sudo",
					Args: []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
				},
				ServiceNameGenerated: false,
			},
		},
		{
			name: "service_name_source_set_dd_service_used_jee_jboss",
			u: USMConfigPropsFinder{
				Logger:            logger,
				GenerateDDService: false,
			},
			pi: ProcessInfo{
				FileName: "/usr/bin/java",
				Args: []string{
					"-D[Standalone]",
					"-Djavax.net.ssl.trustStoreType=jks",
					"-Djavax.net.ssl.trustStore=/tps/security/truststores/preprod/cacerts",
					"-Dtomcatkeystorefile=/tps/security/truststores/preprod/tomcatstore.jks",
					"-Dtomcatkeystorepass=tomcat-ssl",
					"-Djboss.jvmroute.name=server204ab",
					"-XX:NewSize=1024m",
					"-XX:MaxNewSize=1024m",
					"-XX:MetaspaceSize=512m",
					"-XX:MaxMetaspaceSize=512m",
					"-XX:ThreadStackSize=256",
					"-Xms3072m",
					"-Xmx3072m",
					"-XX:+DisableExplicitGC",
					"-XX:+HeapDumpOnOutOfMemoryError",
					"-XX:+PrintClassHistogram",
					"-XX:+PrintGCDetails",
					"-XX:+PrintGCDateStamps",
					"-XX:MaxJavaStackTraceDepth=-1",
					"-Dorg.jboss.serial.sync_binary_formats=true",
					"-XX:+UseConcMarkSweepGC",
					"-XX:+UseParNewGC",
					"-XX:+CMSClassUnloadingEnabled",
					"-Djava.awt.headless=true",
					"-Djava.net.preferIPv4Stack=true",
					"-Djava.security.krb5.conf=/opt/jbinstall/kerberos/krb5.conf",
					"-Djava.util.logging.manager=org.jboss.logmanager.LogManager",
					"-Xbootclasspath/p:/opt/jbinstall/jboss-eap-6414GA-A/modules/system/layers/base/.overlays/layer-base-jboss-eap-*/org/jboss/logmanager/main/jboss-logmanager-*.jar",
					"-Djavax.security.auth.useSubjectCredsOnly=false",
					"-Djboss.as.management.blocking.timeout=300",
					"-Djboss.default.jgroups.stack=tcp",
					"-Djboss.platform.mbeanserver",
					"-Djboss.server.log.dir=/opt/jbinstall/logs/dapp204ab",
					"-Dorg.apache.tomcat.util.http.Parameters.MAX_COUNT=102400",
					"-Dsun.net.http.allowRestrictedHeaders=true",
					"-Dsun.net.inetaddr.ttl=15",
					"-Dsun.rmi.dgc.client.gcInterval=3600000",
					"-Dsun.rmi.dgc.server.gcInterval=3600000",
					"-Djboss.modules.system.pkgs=com.sun.crypto.provider",
					"-Dorg.jboss.boot.log.file=/opt/jblogs/dapp204ab/server.log",
					"-Dlogging.configuration=file:/opt/jbinstall/jboss-eap-aa-A/eee/configuration/logging.properties",
					"-jar",
					"/opt/jbinstall/jboss-eap-6414GA-A/jboss-modules.jar",
					"-mp",
					"/opt/jbinstall/deployedmodules/aa:/opt/jbinstall/jboss-eap-6414GA-A/modules",
					"-jaxpmodule",
					"javax.xml.jaxp-provider",
					"org.jboss.as.standalone",
					"-Djboss.home.dir=/opt/jbinstall/jboss-eap-6414GA-A",
					"-Djboss.server.base.dir=/opt/jbinstall/jboss-eap-6414GA-A/dapp204ab",
					"-Djboss.node.name=dapp204ab",
					"-Djboss.server.base.dir=/opt/jbinstall/jboss-eap-6414GA-A/dapp204ab",
					"-b",
					"my.public.ip",
					"-bmanagement",
					"my.dzm.ip",
					"-c",
					"standalone-full-ha.xml",
					"-P",
					"/tps/instance.env/local/ee/aa/ee.properties",
				},
				Envs:              []string{"DD_SERVICE=my_name", "MY_NAME=asdf", "DD_VERSION=1.0"},
				ServiceNameSource: "env:MY_NAME",
			},
			props: ConfigProps{
				ServiceProps: ServiceProps{
					DDName:    "my_name",
					ConfigKey: "my_name",
				},
				Version: "1.0",
				ProcessProps: ProcessProps{
					Path: "/usr/bin/java",
					Args: []string{
						"-D[Standalone]",
						"-Djavax.net.ssl.trustStoreType=jks",
						"-Djavax.net.ssl.trustStore=/tps/security/truststores/preprod/cacerts",
						"-Dtomcatkeystorefile=/tps/security/truststores/preprod/tomcatstore.jks",
						"-Dtomcatkeystorepass=tomcat-ssl",
						"-Djboss.jvmroute.name=server204ab",
						"-XX:NewSize=1024m",
						"-XX:MaxNewSize=1024m",
						"-XX:MetaspaceSize=512m",
						"-XX:MaxMetaspaceSize=512m",
						"-XX:ThreadStackSize=256",
						"-Xms3072m",
						"-Xmx3072m",
						"-XX:+DisableExplicitGC",
						"-XX:+HeapDumpOnOutOfMemoryError",
						"-XX:+PrintClassHistogram",
						"-XX:+PrintGCDetails",
						"-XX:+PrintGCDateStamps",
						"-XX:MaxJavaStackTraceDepth=-1",
						"-Dorg.jboss.serial.sync_binary_formats=true",
						"-XX:+UseConcMarkSweepGC",
						"-XX:+UseParNewGC",
						"-XX:+CMSClassUnloadingEnabled",
						"-Djava.awt.headless=true",
						"-Djava.net.preferIPv4Stack=true",
						"-Djava.security.krb5.conf=/opt/jbinstall/kerberos/krb5.conf",
						"-Djava.util.logging.manager=org.jboss.logmanager.LogManager",
						"-Xbootclasspath/p:/opt/jbinstall/jboss-eap-6414GA-A/modules/system/layers/base/.overlays/layer-base-jboss-eap-*/org/jboss/logmanager/main/jboss-logmanager-*.jar",
						"-Djavax.security.auth.useSubjectCredsOnly=false",
						"-Djboss.as.management.blocking.timeout=300",
						"-Djboss.default.jgroups.stack=tcp",
						"-Djboss.platform.mbeanserver",
						"-Djboss.server.log.dir=/opt/jbinstall/logs/dapp204ab",
						"-Dorg.apache.tomcat.util.http.Parameters.MAX_COUNT=102400",
						"-Dsun.net.http.allowRestrictedHeaders=true",
						"-Dsun.net.inetaddr.ttl=15",
						"-Dsun.rmi.dgc.client.gcInterval=3600000",
						"-Dsun.rmi.dgc.server.gcInterval=3600000",
						"-Djboss.modules.system.pkgs=com.sun.crypto.provider",
						"-Dorg.jboss.boot.log.file=/opt/jblogs/dapp204ab/server.log",
						"-Dlogging.configuration=file:/opt/jbinstall/jboss-eap-aa-A/eee/configuration/logging.properties",
						"-jar",
						"/opt/jbinstall/jboss-eap-6414GA-A/jboss-modules.jar",
						"-mp",
						"/opt/jbinstall/deployedmodules/aa:/opt/jbinstall/jboss-eap-6414GA-A/modules",
						"-jaxpmodule",
						"javax.xml.jaxp-provider",
						"org.jboss.as.standalone",
						"-Djboss.home.dir=/opt/jbinstall/jboss-eap-6414GA-A",
						"-Djboss.server.base.dir=/opt/jbinstall/jboss-eap-6414GA-A/dapp204ab",
						"-Djboss.node.name=dapp204ab",
						"-Djboss.server.base.dir=/opt/jbinstall/jboss-eap-6414GA-A/dapp204ab",
						"-b",
						"my.public.ip",
						"-bmanagement",
						"my.dzm.ip",
						"-c",
						"standalone-full-ha.xml",
						"-P",
						"/tps/instance.env/local/ee/aa/ee.properties",
					},
				},
				ServiceNameGenerated: false,
			},
		},
		{
			name: "service_name_source_set_not_used",
			u: USMConfigPropsFinder{
				Logger:            logger,
				GenerateDDService: false,
			},
			pi: ProcessInfo{
				FileName:          "/usr/bin/sudo",
				Args:              []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
				Envs:              []string{"NOT_MY_NAME=asdf", "DD_VERSION=1.0"},
				ServiceNameSource: "env:MY_NAME",
			},
			props: ConfigProps{
				ServiceProps: ServiceProps{},
				Version:      "1.0",
				ProcessProps: ProcessProps{
					Path: "/usr/bin/sudo",
					Args: []string{"sudo", "-E", "-u", "dog", "/usr/local/bin/myApp", "-items=0,1,2,3", "-foo=bar"},
				},
				ServiceNameGenerated: false,
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			props, err := d.u.FindEnvAndService(d.pi)
			if err != nil {
				t.Fatal("unexpected error", err)
			}
			if diff := cmp.Diff(props, d.props); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestProcessor_Parser(t *testing.T) {
	logger := zap.NewNop()
	tempDir := t.TempDir()
	// set up placeholder installation locations for testing
	// put in placeholder install locations
	for _, lang := range []string{"java", "python", "ruby", "nodejs", "dotnet"} {
		_ = os.MkdirAll(filepath.Join(tempDir, lang), 0755)
	}
	ic := InjectConfig{
		ImmediateTelemetry:   true,
		Platform:             PlatformDocker,
		IgnoredArguments:     IgnoredArguments{},
		InstallerPackagePath: tempDir,
		DebRpmPackagePath:    tempDir,
	}
	cle := NewCommandLineEvaluator(logger, ic)
	p := Processor{Logger: logger, CLE: cle,
		ConfigPropsFinder: USMConfigPropsFinder{
			Logger:            logger,
			GenerateDDService: true,
		},
	}
	data := []struct {
		testName string
		f        func(props ConfigProps) (LibraryConfig, error)
		pi       ProcessInfo
		pir      ProcessInfoResult
		errMsg   string
	}{
		{
			testName: "unmanaged_service",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{}, nil
			},
			pi:  ProcessInfo{FileName: "tfunc", Args: []string{"a", "b"}, Envs: []string{"x=y"}},
			pir: ProcessInfoResult{ProcessInfo: ProcessInfo{FileName: "tfunc", Args: []string{"a", "b"}, Envs: []string{"x=y"}}, Found: false},
		},
		{
			testName: "java",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Tracing:             MakePointer(true),
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args: []string{
						"java", "-jar", "Foo.jar",
					},
				},
				Found: true,
				EnvsToUpdate: []EnvVar{
					{Key: "JAVA_TOOL_OPTIONS", Value: "-javaagent:" + DebRPMLibraryPath + "/java/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""},
					{Key: "DD_SERVICE", Value: "Foo"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer,service_name"},
				},
			},
		},
		{
			testName: "java_javaagent_set",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Tracing:             MakePointer(true),
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-javaagent:/lib/dd/dd-java-agent.jar", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language jvm: Service is already instrumented",
		},
		{
			testName: "java_javaagent_JAVA_TOOL_OPTIONS_set",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Tracing:             MakePointer(true),
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JAVA_TOOL_OPTIONS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language jvm: Service is already instrumented",
		},
		{
			testName: "java_javaagent__JAVA_OPTIONS_set",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Tracing:             MakePointer(true),
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "_JAVA_OPTIONS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language jvm: Service is already instrumented",
		},
		{
			testName: "java_javaagent_JDK_JAVA_OPTIONS_set",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Tracing:             MakePointer(true),
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JDK_JAVA_OPTIONS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language jvm: Service is already instrumented",
		},
		{
			testName: "java_javaagent_JAVA_OPTIONS_set",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Tracing:             MakePointer(true),
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JAVA_OPTIONS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language jvm: Service is already instrumented",
		},
		{
			testName: "java_javaagent_CATALINA_OPTS_set",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Tracing:             MakePointer(true),
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "CATALINA_OPTS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language jvm: Service is already instrumented",
		},
		{
			testName: "java_javaagent_JDPA_OPTS_set",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Tracing:             MakePointer(true),
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JDPA_OPTS=-javaagent:/lib/dd/dd-java-agent.jar"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language jvm: Service is already instrumented",
		},
		{
			testName: "java_JAVA_TOOL_OPTIONS_set",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Tracing:             MakePointer(true),
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "JAVA_TOOL_OPTIONS=-Xmx1024m"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args: []string{
						"java", "-jar", "Foo.jar",
					},
					NewEnvs: []EnvVar{
						{Key: "JAVA_TOOL_OPTIONS", Value: "-Xmx1024m -javaagent:" + DebRPMLibraryPath + "/java/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""},
						{Key: "DD_SERVICE", Value: "Foo"},
						{Key: "DD_LOGS_INJECTION", Value: "true"},
						{Key: "DD_TRACE_ENABLED", Value: "true"},
						{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
						{Key: "DD_INJECTION_ENABLED", Value: "tracer,service_name"},
					},
				},
				Found: true,
			},
		},
		{
			testName: "node",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Version:        1,
					Tracing:        MakePointer(true),
					LogInjection:   MakePointer(true),
					HealthMetrics:  MakePointer(true),
					RuntimeMetrics: MakePointer(true),
				}, nil
			},
			pi: ProcessInfo{
				FileName: "/usr/local/bin/node",
				Args:     []string{"/usr/local/bin/node", "--require", "@something/customer-boot/bootstrap", "server.js"},
				Envs:     []string{"DD_SERVICE=bank-login-app"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "/usr/local/bin/node",
					Args: []string{
						"/usr/local/bin/node", "--require", "@something/customer-boot/bootstrap", "server.js",
					},
					Envs: []string{},
				},
				Found: true,
				EnvsToUpdate: []EnvVar{
					{Key: "NODE_OPTIONS", Value: "--require " + DebRPMLibraryPath + "/nodejs/node_modules/dd-trace/init"},
					{Key: "DD_SERVICE", Value: "bank-login-app"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACING_ENABLED", Value: "true"},
					{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
					{Key: "DD_RUNTIME_METRICS_ENABLED", Value: "true"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
				},
			},
		},
		{
			testName: "node_node_options",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Version:        1,
					Tracing:        MakePointer(true),
					LogInjection:   MakePointer(true),
					HealthMetrics:  MakePointer(true),
					RuntimeMetrics: MakePointer(true),
				}, nil
			},
			pi: ProcessInfo{
				FileName: "/usr/local/bin/node",
				Args:     []string{"/usr/local/bin/node", "--require", "@something/customer-boot/bootstrap", "server.js"},
				Envs:     []string{"DD_SERVICE=bank-login-app", "NODE_OPTIONS=--require another/thing"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "/usr/local/bin/node",
					Args: []string{
						"/usr/local/bin/node", "--require", "@something/customer-boot/bootstrap", "server.js",
					},
					NewEnvs: []EnvVar{
						{Key: "NODE_OPTIONS", Value: "--require another/thing --require " + DebRPMLibraryPath + "/nodejs/node_modules/dd-trace/init"},
						{Key: "DD_SERVICE", Value: "bank-login-app"},
						{Key: "DD_LOGS_INJECTION", Value: "true"},
						{Key: "DD_TRACING_ENABLED", Value: "true"},
						{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
						{Key: "DD_RUNTIME_METRICS_ENABLED", Value: "true"},
						{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
					},
				},
				Found: true,
			},
		},
		{
			testName: "node with package.js",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Version:        1,
					Tracing:        MakePointer(true),
					LogInjection:   MakePointer(true),
					HealthMetrics:  MakePointer(true),
					RuntimeMetrics: MakePointer(true),
				}, nil
			},
			pi: ProcessInfo{
				FileName: "/usr/local/bin/node",
				Args:     []string{"/usr/local/bin/node", "usm/testdata/index.js"},
				Envs:     []string{"NODE_OPTIONS=--require another/thing"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "/usr/local/bin/node",
					Args: []string{
						"/usr/local/bin/node", "usm/testdata/index.js",
					},
					NewEnvs: []EnvVar{
						{Key: "NODE_OPTIONS", Value: "--require another/thing --require " + DebRPMLibraryPath + "/nodejs/node_modules/dd-trace/init"},
						{Key: "DD_LOGS_INJECTION", Value: "true"},
						{Key: "DD_TRACING_ENABLED", Value: "true"},
						{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
						{Key: "DD_RUNTIME_METRICS_ENABLED", Value: "true"},
						{Key: "DD_INJECTION_ENABLED", Value: "tracer"},
						{Key: "DD_SERVICE", Value: "my-awesome-package"},
					},
				},
				Found: true,
			},
		},
		{
			testName: "docker_build_dotnet",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Version:        1,
					Tracing:        MakePointer(true),
					LogInjection:   MakePointer(true),
					HealthMetrics:  MakePointer(true),
					RuntimeMetrics: MakePointer(true),
				}, nil
			},
			pi: ProcessInfo{
				FileName: "/usr/bin/docker",
				Args:     []string{"/usr/bin/docker", "docker", "compose", "up", "dotnet"},
				Envs:     []string{},
				FindFile: stubFindFile,
			},
		},
		{
			testName: "java_ust_set",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Tracing:             MakePointer(true),
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
					//ProfilingEnabled: true,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-jar", "Foo.jar"},
				Envs:     []string{"FOO=BAR", "DD_ENV=dev", "DD_SERVICE=my-service", "DD_VERSION=1.0"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "java",
					Args: []string{
						"java", "-jar", "Foo.jar",
					},
					Envs: []string{},
				},
				Found: true,
				EnvsToUpdate: []EnvVar{
					{Key: "DD_SERVICE", Value: "my-service"},
					{Key: "DD_VERSION", Value: "1.0"},
					{Key: "DD_ENV", Value: "dev"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
					{Key: "JAVA_TOOL_OPTIONS", Value: "-javaagent:" + DebRPMLibraryPath + "/java/dd-java-agent.jar -XX:+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier.sh %p\""},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer,service_name"},
				},
			},
		},
		{
			testName: "java_version",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Tracing:             MakePointer(true),
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "java",
				Args:     []string{"java", "-version"},
				Envs:     []string{"FOO=BAR", "DD_ENV=dev", "DD_SERVICE=my-service", "DD_VERSION=1.0"},
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language jvm: Argument on builtin ignore list",
		},
		{
			testName: "dotnet",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Tracing:             MakePointer(true),
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
					//ProfilingEnabled: true,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "dotnet",
				Args:     []string{"dotnet", "myproc.dll"},
				Envs: []string{
					"FOO=BAR",
				},
				FindFile: stubFindFile,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{
					FileName: "dotnet",
					Args:     []string{"dotnet", "myproc.dll"},
				},
				Found: true,
				EnvsToUpdate: []EnvVar{
					{Key: "DD_SERVICE", Value: "myproc"},
					{Key: "DD_LOGS_INJECTION", Value: "true"},
					{Key: "DD_TRACE_ENABLED", Value: "true"},
					{Key: "DD_TAGS", Value: "_dd.injection.mode:docker"},
					{Key: "DD_DOTNET_TRACER_HOME", Value: DebRPMLibraryPath + "/dotnet"},
					{Key: "CORECLR_ENABLE_PROFILING", Value: "1"},
					{Key: "CORECLR_PROFILER", Value: "{846F5F1C-F9AE-4B07-969E-05C26BC060D8}"},
					{Key: "CORECLR_PROFILER_PATH", Value: DebRPMLibraryPath + "/dotnet/Datadog.Trace.ClrProfiler.Native.so"},
					{Key: "DD_INJECTION_ENABLED", Value: "tracer,service_name"},
				},
			},
		},
		{
			testName: "dotnet_already_instrumented",
			f: func(props ConfigProps) (LibraryConfig, error) {
				return LibraryConfig{
					Tracing:             MakePointer(true),
					LogInjection:        MakePointer(true),
					TracingSamplingRate: nil,
					//ProfilingEnabled: true,
				}, nil
			},
			pi: ProcessInfo{
				FileName: "dotnet",
				Args:     []string{"dotnet", "myproc.dll"},
				Envs: []string{
					"FOO=BAR",
					"CORECLR_ENABLE_PROFILING=1",
					"CORECLR_PROFILER={846F5F1C-F9AE-4B07-969E-05C26BC060D8}",
					"CORECLR_PROFILER_PATH=/opt/datadog/Datadog.Trace.ClrProfiler.Native.so",
					"DD_DOTNET_TRACER_HOME=/opt/datadog",
				},
				FindFile: stubFindFile,
			},
			pir: ProcessInfoResult{
				ProcessInfo: ProcessInfo{},
				Found:       false,
			},
			errMsg: "skipping due to ignore rules for language dotnet: Service is already instrumented",
		},
	}
	var failed bool
	for _, d := range data {
		if failed {
			break
		}
		if d.testName == "dotnet" && runtime.GOOS != "linux" {
			t.Skip("skipping .NET test on non-linux platform; TODO we should test the error")
			continue
		}
		t.Run(d.testName, func(t *testing.T) {
			result, err := p.Parser(context.Background(), d.pi)
			if len(d.errMsg) > 0 {
				require.NotNil(t, err)
				assert.Equal(t, d.errMsg, err.Error())
			} else {
				assert.Nil(t, err)
			}
			failed = !assert.ElementsMatch(t, d.pir.Envs, result.Envs)
		})
	}
}

//nolint:unused
//lint:ignore U1000 keeping this function around for now
func pirComparator(a ProcessInfoResult, b ProcessInfoResult) bool {
	// take care of the easy stuff
	if !reflect.DeepEqual(a.Args, b.Args) || a.FileName != b.FileName || a.Found != b.Found {
		return false
	}
	// compare env (add all to set, then remove all from set)
	am := map[string]string{}
	for _, v := range a.EnvsToUpdate {
		am[v.Key] = v.Value
	}
	bm := map[string]string{}
	for _, v := range b.EnvsToUpdate {
		bm[v.Key] = v.Value
	}
	return reflect.DeepEqual(am, bm)
}

func TestProcessInfo_FileReader(t *testing.T) {
	data := []struct {
		name string
		pi   ProcessInfo
		ok   bool
	}{
		{
			name: "basic",
			pi: ProcessInfo{
				FileName: "gunicorn",
				Args:     nil,
				Envs:     []string{"PATH=./testdata/match:./testdata/dev"},
			},
			ok: true,
		},
		{
			name: "swap_path_basic",
			pi: ProcessInfo{
				FileName: "gunicorn",
				Args:     nil,
				Envs:     []string{"PATH=./testdata/dev:./testdata/match"},
			},
			ok: true,
		},
		{
			name: "not_present",
			pi: ProcessInfo{
				FileName: "not_present",
				Args:     nil,
				Envs:     []string{"PATH=./testdata/dev:./testdata/match"},
			},
			ok: false,
		},
		{
			name: "not_present_absolute",
			pi: ProcessInfo{
				FileName: "/not_present",
				Args:     nil,
				Envs:     []string{"PATH=./testdata/dev:./testdata/match"},
			},
			ok: false,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			f, ok := d.pi.FileReader()
			if ok != d.ok {
				t.Errorf("expected %v, got %v", d.ok, ok)
			}
			if f != nil {
				f.Close()
			}
		})
	}
}

func TestServiceNameSourceParser_evaluate(t *testing.T) {
	data := []struct {
		name              string
		args              []string
		env               []string
		serviceNameSource string
		result            string
	}{
		{
			name:              "nothing",
			args:              []string{"java", "-jar", "Foo.jar"},
			env:               []string{"X=1", "DD_SOMETHING=asdf"},
			serviceNameSource: "",
			result:            "",
		},
		{
			name:              "env_no_match",
			args:              []string{"java", "-jar", "Foo.jar"},
			env:               []string{"X=1", "DD_SOMETHING=asdf"},
			serviceNameSource: "env:MY_NAME",
			result:            "",
		},
		{
			name:              "env_match",
			args:              []string{"java", "-jar", "Foo.jar"},
			env:               []string{"X=1", "DD_SOMETHING=asdf", "MY_NAME=test"},
			serviceNameSource: "env:MY_NAME",
			result:            "test",
		},
		{
			name:              "prop_no_match",
			args:              []string{"java", "-jar", "Foo.jar"},
			env:               []string{"X=1", "DD_SOMETHING=asdf"},
			serviceNameSource: "java_prop:my.name",
			result:            "",
		},
		{
			name:              "prop_match",
			args:              []string{"java", "-jar", "Foo.jar", "-Dmy.name=test"},
			env:               []string{"X=1", "DD_SOMETHING=asdf", "MY_NAME=test2"},
			serviceNameSource: "java_prop:my.name",
			result:            "test",
		},
		{
			name:              "invalid_prefix",
			args:              []string{"java", "-jar", "Foo.jar", "-Dmy.name=test"},
			env:               []string{"X=1", "DD_SOMETHING=asdf", "MY_NAME=test2"},
			serviceNameSource: "invalid:my.name",
			result:            "",
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			s := ServiceNameSourceParser{Args: d.args, Envs: d.env, ServiceNameSource: d.serviceNameSource}
			result := s.evaluate()
			if diff := cmp.Diff(d.result, result); diff != "" {
				t.Error(diff)
			}
		})
	}
}
