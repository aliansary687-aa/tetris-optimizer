package main

import (
	"fmt"
	"os"
)

func main() {
	input, err := validateInput(os.Args)
	if err != nil {
		fmt.Printf("CRITICAL: %v\n", err)
		os.Exit(1)
	}

	blocks, err := validateStructure(input)
	if err != nil {
		fmt.Printf("CRITICAL: %v\n", err)
		os.Exit(1)
	}

	err = allConnected(blocks)
	if err != nil {
		fmt.Printf("CRITICAL: %v\n", err)
		os.Exit(1)
	}
	tetros := normalizeTetrominoes(blocks)
	result := solve(tetros)
	printResult(result)

}
