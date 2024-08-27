package main

import (
	"bytes"
	_ "embed"
	"log"
	"os"
	"strings"
	"text/template"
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
			func(line string) bool {
				return !strings.HasPrefix(line, "#")
			},
		)
	)

	var b bytes.Buffer
	err := tpl.Execute(&b, map[string]interface{}{
		"FullPathNames": fullPathNames,
		"CmdNames":      cmdNames,
		"Patterns":      patterns,
	})
	if err != nil {
		log.Fatalln("while running template:", err)
	}

	err = os.WriteFile("../../deny.go", b.Bytes(), 0666)
	if err != nil {
		log.Println("while writing file:", err)
	}
}

func lines(in string) []string {
	return strings.Split(strings.TrimSpace(in), "\n")
}

func filterUnique(list []string, keep func(string) bool) []string {
	idx := 0
	seen := map[string]bool{}

	for _, n := range list {
		if keep != nil && !keep(n) {
			continue
		}

		if !seen[n] {
			seen[n] = true
			list[idx] = n
			idx++
		}
	}

	clear(list[idx:])
	return list[:idx]
}
