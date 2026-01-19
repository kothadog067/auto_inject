package reno

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	"github.com/DataDog/auto_inject/releaser/pkg/config"
)

func IsInstalled() error {
	_, err := exec.LookPath("reno")
	if err != nil {
		return err
	}

	return nil
}

func GetNextVersion(config *config.Config) (string, error) {
	cmd := exec.Command("reno", "-q", "semver-next")
	cmd.Dir = config.RepoPath

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", err
	}

	version := strings.TrimSpace(out.String())
	if version == "" {
		return "", fmt.Errorf("no version found")
	}

	return version, nil
}

func checkPandocIsInstalled() error {
	_, err := exec.LookPath("pandoc")
	if err != nil {
		return err
	}

	return nil
}

func GetReleaseNotes(config *config.Config, version string) (string, error) {
	var err error
	err = checkPandocIsInstalled()
	if err != nil {
		return "", fmt.Errorf("could not find `pandoc` executable, make sure it is installed")
	}

	renoCmd := exec.Command("reno", "report")
	renoCmd.Dir = config.RepoPath

	pandocCmd := exec.Command(
		"pandoc",
		"-f", "rst",
		"-t", "gfm",
		"--wrap=none",
	)

	pipe, err := renoCmd.StdoutPipe()
	if err != nil {
		return "", err
	}

	var out bytes.Buffer
	pandocCmd.Stdin = pipe
	pandocCmd.Stdout = &out

	if err := renoCmd.Start(); err != nil {
		return "", err
	}

	if err := pandocCmd.Run(); err != nil {
		return "", err
	}

	if err := renoCmd.Wait(); err != nil {
		return "", err
	}

	if err != nil {
		return "", err
	}

	return formatChangelog(out.String(), version)
}

func formatChangelog(changelog string, version string) (string, error) {
	// Remove main title
	changelog = strings.TrimPrefix(changelog, "# Release Notes\n\n")

	// Replace "Unreleased" with the target version
	changelog = strings.Replace(changelog, "## Unreleased", fmt.Sprintf("## %s", version), 1)

	// Extract only the section matching the given version
	sectionHeader := fmt.Sprintf("## %s", version)
	parts := strings.SplitN(changelog, sectionHeader, 2)
	if len(parts) < 2 {
		return "", fmt.Errorf("version section not found")
	}

	// Cut the rest at the next version section, if any
	remaining := parts[1]
	end := strings.Index(remaining, "\n## ")
	if end != -1 {
		remaining = remaining[:end]
	}

	// Optionally enhance markdown output with emoji or emphasis
	changelog = fmt.Sprintf("## 🚀 %s%s", version, remaining)
	changelog = strings.ReplaceAll(changelog, "### New Features", "### ✨ New Features")
	changelog = strings.ReplaceAll(changelog, "### Bug Fixes", "### 🐛 Bug Fixes")
	changelog = strings.ReplaceAll(changelog, "### Improvements", "### 🔧 Improvements")
	changelog = strings.ReplaceAll(changelog, "### Deprecation Notes", "### ⏳ Deprecation Notes")
	changelog = strings.ReplaceAll(changelog, "### Security Issues", "### 🛡️ Security Issues")

	// Cleanup
	changelog = strings.ReplaceAll(changelog, "\n\n<!-- end list -->\n\n", "\n")
	changelog = removeHTMLSpanTags(changelog)

	return changelog, nil
}

func removeHTMLSpanTags(input string) string {
	re := regexp.MustCompile(`<span class="title-ref">(.*?)</span>`)
	return re.ReplaceAllStringFunc(input, func(match string) string {
		submatch := re.FindStringSubmatch(match)
		if len(submatch) > 1 {
			// Unescape backslashes before underscores: DD\_FOO → DD_FOO
			return strings.ReplaceAll(submatch[1], `\_`, `_`)
		}
		return match
	})
}
