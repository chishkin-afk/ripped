package testhelpers

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/joho/godotenv"
)

func LoadTestEnv(t *testing.T) {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}

	for {
		info, err := os.Stat(filepath.Join(dir, "go.mod"))
		if err == nil && !info.IsDir() {
			godotenv.Load(filepath.Join(dir, ".env"))
			return
		}
		if !errors.Is(err, os.ErrNotExist) {
			return
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("repository root not found")
		}

		dir = parent
	}
}

func TestEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
