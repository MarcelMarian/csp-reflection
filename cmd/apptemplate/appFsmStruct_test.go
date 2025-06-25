package main

import (
	"testing"
)

func TestInitFsm(t *testing.T) {
	initFsm()

	if fsmPtr == nil {
		t.Fatalf("Expected fsmPtr to be initialized")
	}

	if fsmPtr.Current() != "Initial" {
		t.Fatalf("Expected initial state to be 'Initial', got %s", fsmPtr.Current())
	}
}
