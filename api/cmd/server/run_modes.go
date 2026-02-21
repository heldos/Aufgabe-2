package main

import (
	"fmt"
	"os"

	"poker/api/internal/poker"
)

func maybeRunModesFromArgs() {
	// Aufruf:
	// cd api
	// go run ./cmd/server modes 1
	// go run ./cmd/server modes 2
	if len(os.Args) < 3 || os.Args[1] != "modes" {
		return
	}

	mode := os.Args[2]

	switch mode {
	case "1":
		out, err := poker.Mode1HTTP()
		if err != nil {
			fmt.Println("ERROR:", err)
			os.Exit(1)
		}
		fmt.Print(out)
		os.Exit(0)

	case "2":
		out, err := poker.Mode2HTTP()
		if err != nil {
			fmt.Println("ERROR:", err)
			os.Exit(1)
		}
		fmt.Print(out)
		os.Exit(0)

	default:
		fmt.Println("Usage: go run ./cmd/server modes <1|2>")
		os.Exit(2)
	}
}
