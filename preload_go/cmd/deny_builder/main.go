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

func main() {
	names := strings.Split(strings.TrimSpace(denyList), "\n")
	t := template.Must(template.New("deny").Parse(denyTemplate))
	var b bytes.Buffer
	err := t.Execute(&b, map[string]interface{}{"Names": names, "NamesString": denyList, "Use": 1})
	if err != nil {
		log.Fatalln("while running template:", err)
	}
	err = os.WriteFile("../../deny.go", b.Bytes(), 0666)
	if err != nil {
		log.Println("while writing file:", err)
	}
}
