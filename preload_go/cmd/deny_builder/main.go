package main

import (
	"bytes"
	_ "embed"
	"log"
	"os"
	"slices"
	"strings"
	"text/template"

	"golang.org/x/exp/maps"
)

// deny lists
var (
	//go:embed deny_list/deny.txt
	denyList string

	//go:embed extended_deny.txt
	extendedDenyList string

	//go:embed cmd_deny_list.txt
	cmdDenyList string

	//go:embed pattern_deny_list.txt
	patternDenyList string

	//go:embed shell_scripts_deny_list.txt
	shellScriptsDenyList string
)

// deny template
var (
	//go:embed deny.go.template
	denyTemplate string
	tpl          = template.Must(template.New("deny").Parse(denyTemplate))
)

func main() {
	var (
		cmdNames      = filterUnique(lines(cmdDenyList), nil)
		patterns      = filterUnique(lines(patternDenyList), nil)
		fullPathNames = filterUnique(
			append(lines(denyList), lines(extendedDenyList)...),
			filterComments,
		)
		shellScripts = filterUnique(lines(shellScriptsDenyList), filterComments)
	)

	var b bytes.Buffer
	err := tpl.Execute(&b, map[string]interface{}{
		"FullPathNames": fullPathNames,
		"CmdNames":      cmdNames,
		"Patterns":      patterns,
		"ShellScripts":  shellScripts,
	})
	if err != nil {
		log.Fatalln("while running template:", err)
	}

	err = os.WriteFile("../../deny_patterns.go", b.Bytes(), 0665)
	if err != nil {
		log.Println("while writing file:", err)
	}
}

func lines(in string) []string {
	return strings.Split(strings.TrimSpace(in), "\n")
}

func filterComments(line string) bool {
	return line != "" && !strings.HasPrefix(line, "#")
}

func filterUnique(list []string, keep func(string) bool) []string {
	unique := map[string]any{}
	for _, n := range list {
		if keep != nil && !keep(n) {
			continue
		}
		unique[n] = nil
	}

	uniqueStrings := maps.Keys(unique)
	slices.Sort(uniqueStrings)
	return uniqueStrings
}
