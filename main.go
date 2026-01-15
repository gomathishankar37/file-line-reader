package main

import (
	"fmt"
	"os"
)

func main() {
	// get command line arguments
	if len(os.Args) < 2 {
		fmt.Println("Please provide a file path as a command line argument.")
		os.Exit(1)
	}

	// read file path from command line argument
	filePath := os.Args[1]

	// open the file
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	line_count := 0
	// create a scanner to read the file line by line
	line_count, err = ReadAndPrintLines(file)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		os.Exit(1)
	}

	// print total number of lines
	fmt.Printf("Total number of lines: %d\n", line_count)
}
