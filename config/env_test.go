package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeDotEnv(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// unsetenv removes key for this test and restores it afterwards.
func unsetenv(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "")
	os.Unsetenv(key)
}

func TestLoadDotEnvMissingFile(t *testing.T) {
	if err := loadDotEnv(filepath.Join(t.TempDir(), ".env")); err != nil {
		t.Errorf("a missing .env must not be an error, got %v", err)
	}
}

func TestLoadDotEnvEnvironmentWins(t *testing.T) {
	t.Setenv("ENVI_TEST_SET", "from-environment")
	unsetenv(t, "ENVI_TEST_UNSET")
	path := writeDotEnv(t, "ENVI_TEST_SET=from-file\nENVI_TEST_UNSET=from-file\n")

	if err := loadDotEnv(path); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("ENVI_TEST_SET"); got != "from-environment" {
		t.Errorf("set variable = %q, the file must not override it", got)
	}
	if got := os.Getenv("ENVI_TEST_UNSET"); got != "from-file" {
		t.Errorf("unset variable = %q, want it filled from the file", got)
	}
}

func TestLoadDotEnvBrokenFile(t *testing.T) {
	if err := loadDotEnv(writeDotEnv(t, `DB_PASSWORD="unterminated`)); err == nil {
		t.Error("a .env that cannot be parsed must be an error")
	}
}
