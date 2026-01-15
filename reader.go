package main

import (
	"bufio"
	"fmt"
	"io"
)

func ReadAndPrintLines(reader io.Reader) (int, error) {
	line_count := 0
	scanner := bufio.NewScanner(reader)

	for scanner.Scan() {
		line := scanner.Text()
		fmt.Printf("%d. %s\n", line_count+1, line)
		line_count++
	}

	// check for errors during scanning
	if err := scanner.Err(); err != nil {
		return line_count, err
	}
	return line_count, nil
}
