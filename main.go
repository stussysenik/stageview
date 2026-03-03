package main

import (
	"fmt"
	"os"

	"stageview/app"
)

func main() {
	path := "."
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	// Validate the path exists and is a directory.
	info, err := os.Stat(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "stageview: %v\n", err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "stageview: %s is not a directory\n", path)
		os.Exit(1)
	}

	a := app.New(path)
	a.Run()
}
