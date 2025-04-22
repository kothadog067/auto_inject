package main

import (
	"log"

	"github.com/DataDog/auto_inject/releaser/cmd"
	"github.com/joho/godotenv"
)

func main() {
	// Read .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	cmd.Execute()
}
