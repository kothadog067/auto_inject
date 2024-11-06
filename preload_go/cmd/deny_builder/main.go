package main

import (
	"bufio"
	"bytes"
	"embed"
	"io/fs"
	"log"
	"os"
	"path"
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

	//go:embed deny_list/distro_lists/deny_*.txt
	distroDenyList embed.FS
)

// deny template
var (
	//go:embed deny.go.template
	denyTemplate string
	tpl          = template.Must(template.New("deny").Parse(denyTemplate))
)

func main() {
	var (
		fsLines       = linesFromFs(distroDenyList)
		cmdNames      = filterUnique(lines(cmdDenyList), nil)
		patterns      = filterUnique(lines(patternDenyList), nil)
		fullPathNames = filterUnique(
			append(append(lines(denyList), lines(extendedDenyList)...), fsLines...),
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

func linesFromFs(embedded embed.FS) []string {

	readFile := func(name string) []string {
		var lines []string

		// Open each file
		file, err := embedded.Open(name)
		if err != nil {
			log.Fatalln("while reading file", err)
		}
		defer func(file fs.File) {
			_ = file.Close()
		}(file)

		// Read file line by line
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			lines = append(lines, strings.TrimSpace(scanner.Text()))
		}

		if err := scanner.Err(); err != nil {
			log.Fatal("while reading line", err)
		}
		return lines
	}

	var readDir func(name string) []string
	readDir = func(name string) []string {
		var lines []string

		entries, err := embedded.ReadDir(name)
		if err != nil {
			log.Fatalln("while reading directory", err)
			return nil
		}

		for _, entry := range entries {
			// Skip directories, we shouldn't have any
			pathName := path.Join(name, entry.Name())
			if entry.IsDir() {
				dirResults := readDir(pathName)
				lines = append(lines, dirResults...)
			} else {
				fileResults := readFile(pathName)
				lines = append(lines, fileResults...)
			}
		}

		return lines
	}

	return readDir(".")
}
