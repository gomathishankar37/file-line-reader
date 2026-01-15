package main

import (
	"flag"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Build flag for debug mode
var debug = flag.Bool("debug", false, "Enable debug logging in tests")

// Helper function to run the main program with given arguments and capture output
func runProgram(t *testing.T, args ...string) (string, int) {
	// Build the program first
	cmd := exec.Command("go", "build", "-o", "filereader_test", ".") // specify output binary name
	if err := cmd.Run(); err != nil {                                      // build failed
		t.Fatalf("Failed to build program: %v", err)
	}
	defer os.Remove("filereader_test")

	// run with args
	runCmd := exec.Command("./filereader_test", args...) // use built binary to run
	output, err := runCmd.CombinedOutput()               // capture both stdout and stderr

	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok { // get exit code
			exitCode = exitErr.ExitCode()
		}
	}
	if *debug {
		// Test Log output for debugging
		t.Logf("Running with args: %v", args)
		t.Logf("Exit code: %d", exitCode)
		t.Logf("Output:\n%s", output)
		t.Logf("---\n\n")
	}

	return string(output), exitCode
}

// Test 1: Normal file with content
func TestNormalFile(t *testing.T) {
	output, exitCode := runProgram(t, "sample.txt")

	if exitCode != 0 {
		t.Fatalf("Expected exit code 0, got %d", exitCode)
	}

	expectedLines := []string{
		"1. Hello, Go!",
		"2. This is line two.",
		"3. Learning file I/O is fun.",
		"Total number of lines: 3",
	}

	for _, line := range expectedLines {
		if !strings.Contains(output, line) {
			t.Errorf("Expected output to contain: %q", line)
		}
	}
}

// Test 2: Empty file
func TestEmptyFile(t *testing.T) {
	emptyFile := "zero.txt"
	file, err := os.Create(emptyFile)
	if err != nil {
		t.Fatalf("Failed to create empty file: %v", err)
	}
	file.Close()
	defer os.Remove(emptyFile)

	output, exitCode := runProgram(t, emptyFile)

	if exitCode != 0 {
		t.Fatalf("Expected exit code 0, got %d", exitCode)
	}

	expected := "Total number of lines: 0"
	if !strings.Contains(output, expected) {
		t.Errorf("Expected output to contain: %q", expected)
	}
}

// Test 3: File with no read permissions
func TestNoReadPermissionFile(t *testing.T) {
	noPermFile := "noperm.txt"
	file, err := os.Create(noPermFile)
	if err != nil {
		t.Fatalf("Failed to create no-permission file: %v", err)
	}
	file.WriteString("secret content\n")
	file.Close()

	// Remove read permissions
	os.Chmod(noPermFile, 0000)
	defer os.Remove(noPermFile)

	output, exitCode := runProgram(t, noPermFile)

	if exitCode == 0 {
		t.Fatalf("Expected non-zero exit code for no-permission file")
	}

	expected := "Error opening file"
	if !strings.Contains(output, expected) {
		t.Errorf("Expected output to contain: %q", expected)
	}
}

// Test 4: Non-existent file
func TestNonExistentFile(t *testing.T) {
	nonExistentFile := "doesnotexist.txt"
	output, exitCode := runProgram(t, nonExistentFile)

	if exitCode == 0 {
		t.Fatalf("Expected non-zero exit code for non-existent file")
	}

	expected := "Error opening file"
	if !strings.Contains(output, expected) {
		t.Errorf("Expected output to contain: %q", expected)
	}
}

// Test 5: No command line argument
func TestNoArgument(t *testing.T) {
	output, exitCode := runProgram(t)

	if exitCode != 1 {
		t.Fatalf("Expected exit code 1 when no argument is provided, got %d", exitCode)
	}

	expected := "Please provide a file path as a command line argument."
	if !strings.Contains(output, expected) {
		t.Errorf("Expected output to contain: %q", expected)
	}
}

// Test 6: File with special characters
func TestSpecialCharacterFile(t *testing.T) {
	specialFile := "special.txt"
	content := "!@#$%^&*()\nこんにちは\n😊\n"
	err := os.WriteFile(specialFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create special character file: %v", err)
	}
	defer os.Remove(specialFile)

	output, exitCode := runProgram(t, specialFile)

	if exitCode != 0 {
		t.Fatalf("Expected exit code 0, got %d", exitCode)
	}
	expectedLines := []string{
		"1. !@#$%^&*()",
		"2. こんにちは",
		"3. 😊",
		"Total number of lines: 3",
	}

	for _, line := range expectedLines {
		if !strings.Contains(output, line) {
			t.Errorf("Expected output to contain: %q", line)
		}
	}
}
