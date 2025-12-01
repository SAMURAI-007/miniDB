package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func runCLI(t *testing.T, dataFile string, args ...string) (string, error) {
	t.Helper()
	resetStore()

	buf := &bytes.Buffer{}
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)

	cmdArgs := append([]string{"--data-file", dataFile}, args...)
	rootCmd.SetArgs(cmdArgs)

	err := rootCmd.Execute()
	return buf.String(), err
}

func TestCLICRUDFlow(t *testing.T) {
	dir := t.TempDir()
	dataFile := filepath.Join(dir, "minidb.json")

	out, err := runCLI(t, dataFile, "upsert", "city", "tehran")
	require.NoError(t, err)
	require.Contains(t, out, "city tehran")

	out, err = runCLI(t, dataFile, "get", "city")
	require.NoError(t, err)
	require.Contains(t, out, "city tehran")

	out, err = runCLI(t, dataFile, "list")
	require.NoError(t, err)
	require.Contains(t, out, "city tehran")

	out, err = runCLI(t, dataFile, "count")
	require.NoError(t, err)
	require.Contains(t, out, "1")

	out, err = runCLI(t, dataFile, "delete", "city")
	require.NoError(t, err)
	require.Contains(t, out, "city tehran")

	_, err = runCLI(t, dataFile, "get", "city")
	require.Error(t, err)
}

func TestBulkUpsertFromFile(t *testing.T) {
	dir := t.TempDir()
	dataFile := filepath.Join(dir, "minidb.json")
	input := filepath.Join(dir, "bulk.txt")

	fileContent := "k1 v1\nk2 some value\n# comment\nk3 value with spaces\n"
	require.NoError(t, os.WriteFile(input, []byte(fileContent), 0o644))

	out, err := runCLI(t, dataFile, "bulkupsert", "--file", input, "--workers", "2")
	require.NoError(t, err)
	require.Contains(t, out, "k3")

	out, err = runCLI(t, dataFile, "list", "k1", "k2", "k3")
	require.NoError(t, err)
	require.Contains(t, out, "k2 some value")
	require.Contains(t, out, "k3 value with spaces")
}
