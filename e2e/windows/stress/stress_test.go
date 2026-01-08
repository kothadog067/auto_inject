package stress

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/DataDog/datadog-agent/test/new-e2e/pkg/components"
	testCommon "github.com/DataDog/windows-drivers/test/e2e/common"
)

// StressSuite implements StressTestSuite and StressTestCallbacks.
type StressSuite struct {
	testCommon.StressTestBaseSuite
}

// TestStressSuite runs the stress tests.
func TestStressSuite(t *testing.T) {
	ddinjectorKomposerConfig := filepath.Join(testCommon.StressFolder, "ddinjector_komposer_config.yaml")

	stressConfig := testCommon.StressTestConfig{
		StackNamePrefix:    "auto-inject-stress",
		KomposerConfigPath: ddinjectorKomposerConfig,
	}

	s := &StressSuite{}
	testCommon.RunStress(t, s, &stressConfig, s)
}

// Install performs installation.
func (s *StressSuite) Install(host *components.RemoteHost) error {
	s.T().Log("Installing Datadog installer...")

	// Get CI_PIPELINE_ID to construct package version
	pipelineID := os.Getenv("CI_PIPELINE_ID")
	if pipelineID == "" {
		return fmt.Errorf("CI_PIPELINE_ID environment variable not set")
	}
	packageVersion := fmt.Sprintf("pipeline-%s", pipelineID)
	s.T().Logf("Using package version: %s", packageVersion)

	installScript := fmt.Sprintf(`
$env:DD_INSTALLER_REGISTRY_URL_APM_INJECT_PACKAGE = 'installtesting.datad0g.com';
$env:DD_INSTALLER_DEFAULT_PKG_VERSION_DATADOG_APM_INJECT = '%s';
$env:DD_APM_INSTRUMENTATION_ENABLED = 'host';
$env:DD_APM_INSTRUMENTATION_LIBRARIES = 'dotnet:3,java:1';
(New-Object System.Net.WebClient).DownloadFile('https://install.datadoghq.com/datadog-installer-x86_64.exe', 'C:\Windows\SystemTemp\datadog-installer-x86_64.exe');
C:\Windows\SystemTemp\datadog-installer-x86_64.exe
`, packageVersion)

	out, err := host.Execute(installScript)
	if out != "" {
		s.T().Logf("Install output:\n%s\n", out)
	}
	if err != nil {
		return fmt.Errorf("failed to install: %w", err)
	}

	s.T().Log("OCI package installation complete")

	// Get project directory - either from CI or determine locally
	ciProjectDir := os.Getenv("CI_PROJECT_DIR")
	if ciProjectDir == "" {
		// When running locally, determine project root
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("failed to get working directory: %w", err)
		}
		// Navigate up to find the project root (e2e/windows/stress -> e2e/windows -> e2e -> project root)
		ciProjectDir = filepath.Join(cwd, "..", "..", "..")
		ciProjectDir, err = filepath.Abs(ciProjectDir)
		if err != nil {
			return fmt.Errorf("failed to resolve project directory: %w", err)
		}
	}
	s.T().Logf("Using project directory: %s", ciProjectDir)

	// Copy komposer config
	ddinjectorKomposerConfig := filepath.Join(testCommon.StressFolder, "ddinjector_komposer_config.yaml")
	err = s.CopyLocalFileToRemote(
		filepath.Join(ciProjectDir, "e2e", "windows", "stress", "ddinjector_komposer_config.yaml"),
		ddinjectorKomposerConfig)
	if err != nil {
		return err
	}

	// Copy enable/disable cycle script
	enableDisableCycleScript := filepath.Join(testCommon.StressFolder, "helpers", "enable_disable_cycle.ps1")
	err = s.CopyLocalFileToRemote(
		filepath.Join(ciProjectDir, "e2e", "windows", "stress", "enable_disable_cycle.ps1"),
		enableDisableCycleScript)
	if err != nil {
		return err
	}

	// Build absolute paths to artifacts
	var validateInjectionProcess64Path, validateInjectionProcess32Path string
	if os.Getenv("CI_PROJECT_DIR") != "" {
		// Artifacts from build-library-windows are stored at dist-${ARCH} in the project root
		validateInjectionProcess64Path = filepath.Join(ciProjectDir, "dist-x64", "bin", "validate_injection_process_x64.exe")
		validateInjectionProcess32Path = filepath.Join(ciProjectDir, "dist-x86", "bin", "validate_injection_process_x86.exe")
		s.T().Logf("CI artifacts path (64-bit): %s", validateInjectionProcess64Path)
		s.T().Logf("CI artifacts path (32-bit): %s", validateInjectionProcess32Path)
	} else {
		buildBase := filepath.Join(ciProjectDir, "src", "windows", "build")
		s.T().Logf("Build base path: %s", buildBase)
		validateInjectionProcess64Path = filepath.Join(buildBase, "tools", "validate_injection_process", "validate_injection_process_x64.exe")
		validateInjectionProcess32Path = filepath.Join(buildBase, "tools", "validate_injection_process", "validate_injection_process_x86.exe")
	}

	s.T().Log("Copying validation helper executables...")
	err = s.CopyLocalFileToRemote(
		validateInjectionProcess64Path,
		filepath.Join(testCommon.StressFolder, "helpers", "validate_injection_process_x64.exe"))
	if err != nil {
		return fmt.Errorf("failed to copy 64-bit validation helper: %w", err)
	}

	err = s.CopyLocalFileToRemote(
		validateInjectionProcess32Path,
		filepath.Join(testCommon.StressFolder, "helpers", "validate_injection_process_x86.exe"))
	if err != nil {
		return fmt.Errorf("failed to copy 32-bit validation helper: %w", err)
	}

	return nil
}

// Uninstall performs uninstallation.
func (s *StressSuite) Uninstall(host *components.RemoteHost) error {
	s.T().Log("Uninstalling...")
	// Add uninstallation logic here
	return nil
}
