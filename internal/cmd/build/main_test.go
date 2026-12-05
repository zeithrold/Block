package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDotenvPreservesDollarSigns(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("OTHER=ignored\nCURSEFORGE_API_KEY=fixture$2a$10\n"), 0600); err != nil {
		t.Fatal(err)
	}
	values, err := dotenv(path)
	if err != nil || len(values) != 1 || values["CURSEFORGE_API_KEY"] != "fixture$2a$10" {
		t.Fatal("did not parse the literal fixture key")
	}
}
