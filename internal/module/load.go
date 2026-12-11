// Package module загружает исходники и сведения о типах одного Go-модуля.
package module

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"
)

// Load возвращает типизированные библиотечные пакеты Go-модуля из каталога dir.
func Load(dir string) ([]*packages.Package, error) {
	root, err := resolveModuleRoot(dir)
	if err != nil {
		return nil, err
	}

	config := &packages.Config{
		Dir:  root,
		Env:  append(os.Environ(), "GOWORK=off"),
		Mode: packages.LoadSyntax | packages.NeedModule,
	}

	pkgs, err := packages.Load(config, "./...")
	if err != nil {
		return nil, fmt.Errorf("discover packages in %s: %w", root, err)
	}

	return selectModuleLibraries(pkgs, filepath.Join(root, "go.mod"))
}

func resolveModuleRoot(dir string) (string, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}

	modPath := filepath.Join(root, "go.mod")
	info, err := os.Stat(modPath)
	if err != nil {
		return "", fmt.Errorf("run metrum from a Go module root: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("run metrum from a Go module root: %s is not a regular file", modPath)
	}
	return root, nil
}

func selectModuleLibraries(pkgs []*packages.Package, modPath string) ([]*packages.Package, error) {
	var libraries []*packages.Package
	var diagnostics []error
	for _, pkg := range pkgs {
		if pkg.Module != nil && pkg.Module.GoMod != modPath {
			continue
		}

		diagnostics = append(diagnostics, packageLoadErrors(pkg)...)
		if pkg.Module != nil && pkg.Name != "main" {
			libraries = append(libraries, pkg)
		}
	}

	if err := errors.Join(diagnostics...); err != nil {
		return nil, err
	}
	return libraries, nil
}

func packageLoadErrors(pkg *packages.Package) []error {
	var diagnostics []error
	for _, diagnostic := range pkg.Errors {
		// По первому файлу go list может присвоить имя main каталогу с разными пакетами.
		if pkg.Name == "main" && !strings.HasPrefix(diagnostic.Msg, "found packages ") {
			continue
		}
		diagnostics = append(diagnostics, fmt.Errorf("%s: %w", pkg.PkgPath, diagnostic))
	}

	if pkg.Name != "main" && pkg.IllTyped && len(diagnostics) == 0 {
		diagnostics = append(diagnostics, fmt.Errorf("%s: package or dependency failed type checking", pkg.PkgPath))
	}
	return diagnostics
}
