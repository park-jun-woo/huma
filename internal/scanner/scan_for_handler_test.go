package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanForHandler_NoMatchingDefinition(t *testing.T) {
	f := filepath.Join(t.TempDir(), "handlers.go")
	os.WriteFile(f, []byte("package main\n\nfunc Other() {}\n"), 0o644)
	if got := scanForHandler(f, normalizeSymbol("CreateUser")); got != 0 {
		t.Fatalf("expected 0 for a file without the handler, got %d", got)
	}
}
