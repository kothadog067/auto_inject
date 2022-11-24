package main

import (
	"flag"
	"log"
	"os"
	"path"
	"strings"
)

var file string

func init() {
	flag.StringVar(&file, "file", "deny.txt", "Path of the deny list")
}

func main() {
	flag.Parse()
	commands := initDenyList(os.Getenv("PATH"))
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatalln("while opening file:", err)
	}
	defer f.Close()
	for _, cmd := range commands {
		if _, err := f.WriteString(cmd + "\n"); err != nil {
			log.Println(err)
		}
	}
}

// initDenyList returns the contents of the PATH components, to be used as the initial deny-list of processes.
// The function expects the value of PATH as argument.
func initDenyList(pathEnv string) []string {
	var commands []string
	paths := strings.Split(pathEnv, ":")
	for _, p := range paths {
		entries, err := os.ReadDir(p)
		if err != nil {
			log.Printf("Skipping %s: %v\n", p, err)
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			commands = append(commands, path.Join(p, e.Name()))
		}
	}
	return commands
}
