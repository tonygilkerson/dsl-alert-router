package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run . <file.yaml>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	spec, err := ParseRouterSpec(raw)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	diags := ValidateRouterSpec(spec)
	if len(diags) == 0 {
		fmt.Println("OK")
		return
	}
	for _, d := range diags {
		fmt.Println(d)
	}
	os.Exit(1)
}