package main

import (
	"flag"
	"log"
	"os"
	"path"
	"strings"
)

var file string

func main() {
	flag.StringVar(&file, "file", "deny.txt", "Path of the deny list")
	flag.Parse()
	commands := initDenyList(os.Getenv("PATH"))
	err := os.WriteFile(file, []byte(commands), 0666)
	if err != nil {
		log.Fatalln("while writing file:", err)
	}
}

// initDenyList returns the contents of the PATH components, to be used as the initial deny-list of processes.
// The function expects the value of PATH as argument.
func initDenyList(pathEnv string) string {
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
			if strings.Contains(e.Name(), "python") {
				continue
			}
			commands = append(commands, path.Join(p, e.Name()))
		}
	}
	return strings.Join(commands, "\n")
}
