package main

import (
	"embed"
	"log"
	"os"

	"slipwise/cmd"
)

//go:embed static/*
var staticFS embed.FS

func main() {
	if err := cmd.Execute(os.Args[1:], staticFS); err != nil {
		log.Fatal(err)
	}
}
