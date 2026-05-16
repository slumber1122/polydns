package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: polydns <command> [args]")
		os.Exit(1)
	}

	command := os.Args[1]
	fmt.Printf("unknown command: %s\n", command)
	os.Exit(1)
}