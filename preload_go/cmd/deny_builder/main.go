package main

import (
	"bytes"
	_ "embed"
	"log"
	"os"
	"strings"
	"text/template"
)

//go:embed deny_list/deny.txt
var denyList string

//go:embed extended_deny.txt
var extendedDenyList string

//go:embed deny.go.template
var denyTemplate string

//go:embed cmd_deny_list.txt
var cmdDenyList string

//go:embed pattern_deny_list.txt
var patternDenyList string

func main() {
	fullPathNames := strings.Split(strings.TrimSpace(denyList), "\n")
	extendedFullPathNames := strings.Split(strings.TrimSpace(extendedDenyList), "\n")
	fullPathNames = append(fullPathNames, extendedFullPathNames...)

	//Remove lines with '#' prefix (comments)
	filteredFullPathNames := make([]string, 0, len(fullPathNames))
	for _, value := range fullPathNames {
		if !strings.HasPrefix(value, "#") {
			filteredFullPathNames = append(filteredFullPathNames, value)
		}
	}

	cmdNames := filter(strings.Split(strings.TrimSpace(cmdDenyList), "\n"))
	patterns := filter(strings.Split(strings.TrimSpace(patternDenyList), "\n"))

	t := template.Must(template.New("deny").Parse(denyTemplate))
	var b bytes.Buffer
	err := t.Execute(&b, map[string]interface{}{
		"FullPathNames": filteredFullPathNames,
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

func filter(list []string) []string {
	idx := 0
	seen := map[string]struct{}{}

	for _, n := range list {
		if _, present := seen[n]; !present {
			seen[n] = struct{}{}
			list[idx] = n
			idx++
		}
	}

	return list[:idx]
}
