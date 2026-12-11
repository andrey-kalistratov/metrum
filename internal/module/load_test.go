package module

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestLoad_SelectsPackagesAndFiles(t *testing.T) {
	// Подготовка.
	parent := copyFixtureTree(t, "build_selection")
	dir := filepath.Join(parent, "root")
	t.Setenv("GOWORK", filepath.Join(parent, "go.work"))

	cases := []struct {
		name  string
		flags string
		files []string
	}{
		{
			name:  "default build",
			files: []string{"main.go"},
		},
		{
			name:  "feature tag",
			flags: "-tags=feature",
			files: []string{"extra.go", "main.go"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Подготовка.
			t.Setenv("GOFLAGS", tc.flags)

			// Действие.
			pkgs, err := Load(dir)

			// Проверка.
			if err != nil || len(pkgs) != 1 {
				t.Fatalf("Load() = %v, %v; want one package", pkgs, err)
			}

			pkg := pkgs[0]
			if pkg.PkgPath != "example.com/root" || pkg.TypesInfo == nil || pkg.Types == nil {
				t.Fatalf("Load() returned %q without the expected package and type information", pkg.PkgPath)
			}
			files := make([]string, 0, len(pkg.Syntax))
			for _, file := range pkg.Syntax {
				files = append(files, filepath.Base(pkg.Fset.Position(file.Package).Filename))
			}
			if diff := cmp.Diff(tc.files, files); diff != "" {
				t.Errorf("compiled files (-want +got):\n%s", diff)
			}
		})
	}
}

func TestLoad_TypesLibraryWithCgoDependency(t *testing.T) {
	// Подготовка.
	cmd := exec.Command("go", "env", "CGO_ENABLED")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go env CGO_ENABLED: %v\n%s", err, output)
	}
	if strings.TrimSpace(string(output)) != "1" {
		t.Skip("cgo is disabled")
	}

	t.Setenv("GOFLAGS", "")
	parent := copyFixtureTree(t, "cgo_dependency")
	dir := filepath.Join(parent, "target")

	// Действие.
	pkgs, err := Load(dir)

	// Проверка.
	if err != nil || len(pkgs) != 1 {
		t.Fatalf("Load() = %v, %v; want one package", pkgs, err)
	}

	pkg := pkgs[0]
	if pkg.PkgPath != "example.com/target" || pkg.TypesInfo == nil || pkg.Types == nil {
		t.Fatalf("Load() returned %q without the expected package and type information", pkg.PkgPath)
	}
	if value := pkg.Types.Scope().Lookup("Value"); value == nil || value.Type().String() != "int" {
		t.Errorf("Value = %v, want a typed int variable", value)
	}
}

func TestLoad_ReportsModuleAndPackageErrors(t *testing.T) {
	cases := []struct {
		name    string
		fixture string
		wantErr string
	}{
		{
			name:    "missing go.mod",
			fixture: "missing_mod_file",
			wantErr: "Go module root",
		},
		{
			name:    "invalid go.mod",
			fixture: "invalid_mod_file",
			wantErr: "go.mod",
		},
		{
			name:    "type error",
			fixture: "type_error",
			wantErr: "undefined: missingName",
		},
		{
			name:    "mixed packages",
			fixture: "mixed_packages",
			wantErr: "found packages main",
		},
		{
			name:    "missing dependency",
			fixture: "missing_dependency",
			wantErr: "example.com/missing",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Подготовка.
			dir := copyFixtureTree(t, tc.fixture)
			t.Setenv("GOFLAGS", "")

			// Действие.
			pkgs, err := Load(dir)

			// Проверка.
			if len(pkgs) != 0 || err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("Load() = %v, %v; want no packages and error containing %q", pkgs, err, tc.wantErr)
			}
		})
	}
}

func copyFixtureTree(t *testing.T, name string) string {
	t.Helper()
	source := filepath.Join("testdata", name)
	dir := t.TempDir()

	if err := os.CopyFS(dir, os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
	return dir
}
