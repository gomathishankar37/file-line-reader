package main

import (
	"strings"
	"testing"
)

// Test reading normal content
func TestReadAndPrintLines(t *testing.T) {
	input := "Line 1\nLine 2\nLine 3\n"
	reader := strings.NewReader(input)

	// Capture output (we'll use a simple approach)
	lineCount, err := ReadAndPrintLines(reader)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if lineCount != 3 {
		t.Errorf("Expected 3 lines, got %d", lineCount)
	}
}

// Test reading empty content
func TestReadAndPrintLinesEmpty(t *testing.T) {
	input := ""
	reader := strings.NewReader(input)

	lineCount, err := ReadAndPrintLines(reader)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if lineCount != 0 {
		t.Errorf("Expected 0 lines, got %d", lineCount)
	}
}

// Test reading single line
func TestReadAndPrintLinesSingle(t *testing.T) {
	input := "Only one line"
	reader := strings.NewReader(input)

	lineCount, err := ReadAndPrintLines(reader)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if lineCount != 1 {
		t.Errorf("Expected 1 line, got %d", lineCount)
	}
}

// Test reading with empty lines
func TestReadAndPrintLinesWithEmpty(t *testing.T) {
	input := "Line 1\n\nLine 3\n"
	reader := strings.NewReader(input)

	lineCount, err := ReadAndPrintLines(reader)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if lineCount != 3 {
		t.Errorf("Expected 3 lines (including empty), got %d", lineCount)
	}
}

// Test reading special characters
func TestReadAndPrintLinesSpecialChars(t *testing.T) {
	input := "!@#$%\nこんにちは\n😊\n"
	reader := strings.NewReader(input)

	lineCount, err := ReadAndPrintLines(reader)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if lineCount != 3 {
		t.Errorf("Expected 3 lines, got %d", lineCount)
	}
}
