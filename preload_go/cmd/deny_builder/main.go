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

//go:embed deny.go.template
var denyTemplate string

//go:embed cmd_deny_list.txt
var cmdDenyList string

//go:embed argument_deny_list.txt
var argumentDenyList string

func main() {
	fullPathNames := strings.Split(strings.TrimSpace(denyList), "\n")
	cmdNames := strings.Split(strings.TrimSpace(cmdDenyList), "\n")
	argumentNames := strings.Split(strings.TrimSpace(argumentDenyList), "\n")

	t := template.Must(template.New("deny").Parse(denyTemplate))
	var b bytes.Buffer
	err := t.Execute(&b, map[string]interface{}{"FullPathNames": fullPathNames, "CmdNames": cmdNames, "ArgumentNames": argumentNames})
	if err != nil {
		log.Fatalln("while running template:", err)
	}
	err = os.WriteFile("../../deny.go", b.Bytes(), 0666)
	if err != nil {
		log.Println("while writing file:", err)
	}
}
