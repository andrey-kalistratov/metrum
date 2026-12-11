package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	binary := buildMetrum(t)

	t.Run("analysis error leaves stdout empty", func(t *testing.T) {
		// Подготовка.
		dir := copyModuleFixture(t, "cases/analysis_error")

		// Действие.
		got := runMetrum(t, binary, dir)

		// Проверка.
		if got.exitCode != 1 || got.stdout != "" || !strings.Contains(got.stderr, "undefined: missingName") {
			t.Errorf("exit code = %d, stdout = %q, stderr = %q; want exit code 1 and a diagnostic without a report",
				got.exitCode, got.stdout, got.stderr)
		}
	})

	cases := []struct {
		name    string
		fixture string
	}{
		{
			name:    "sorted package report",
			fixture: "cases/sorted_report",
		},
		{
			name:    "one package with zero LCOM96b",
			fixture: "examples/helloworld",
		},
		{
			name:    "two packages with positive LCOM96b",
			fixture: "examples/bookshop",
		},
		{
			name:    "different sized packages have equal weight",
			fixture: "cases/weighted_average",
		},
		{
			name:    "all package scores are undefined",
			fixture: "cases/undefined_average",
		},
		{
			name:    "module with only a command",
			fixture: "cases/main_only",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Подготовка.
			dir := copyModuleFixture(t, tc.fixture)
			want := readExpectedReport(t, tc.fixture)

			// Действие.
			got := runMetrum(t, binary, dir)

			// Проверка.
			if got.exitCode != 0 || got.stderr != "" {
				t.Fatalf("exit code = %d, stderr = %q; want success without diagnostics", got.exitCode, got.stderr)
			}
			if got.stdout != want {
				t.Errorf("stdout = %q, want %q", got.stdout, want)
			}
		})
	}
}

type commandResult struct {
	exitCode int
	stdout   string
	stderr   string
}

func buildMetrum(t *testing.T) string {
	t.Helper()

	name := "metrum"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binary := filepath.Join(t.TempDir(), name)

	cmd := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".") //nolint:gosec // Путь назначения создан во временном каталоге теста.
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build metrum: %v\n%s", err, output)
	}

	return binary
}

func runMetrum(t *testing.T, binary, dir string) commandResult {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), binary)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GOFLAGS=")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		t.Fatalf("run metrum: %v", err)
	}

	result := commandResult{
		exitCode: cmd.ProcessState.ExitCode(),
		stdout:   stdout.String(),
		stderr:   stderr.String(),
	}
	return result
}

func copyModuleFixture(t *testing.T, name string) string {
	t.Helper()
	source := filepath.Join("testdata", name, "module")
	dir := t.TempDir()

	if err := os.CopyFS(dir, os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
	return dir
}

func readExpectedReport(t *testing.T, fixture string) string {
	t.Helper()
	report, err := os.ReadFile(filepath.Join("testdata", fixture, "want.txt")) //nolint:gosec // Имя фикстуры задано в тесте.
	if err != nil {
		t.Fatal(err)
	}
	return string(report)
}
