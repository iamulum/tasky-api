// +build !integration

package main

import (
	"os"
	"testing"

	"github.com/joho/godotenv"
)

func TestMain(m *testing.M) {
	// Set testing environment variable
	os.Setenv("TESTING", "true")

	// Load test environment variables
	_ = godotenv.Load("../test.env")

	// Run tests
	code := m.Run()

	// Exit with the test result code
	os.Exit(code)
}

func TestApp(t *testing.T) {
	// This is a placeholder test to ensure the package builds
}
