// Package main реализует команду metrum для расчёта LCOM96b пакетов Go-модуля.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/andrey-kalistratov/metrum/internal/lcom96b"
	"github.com/andrey-kalistratov/metrum/internal/module"
)

func main() {
	if err := writeModuleReport(".", os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func writeModuleReport(dir string, out io.Writer) error {
	pkgs, err := module.Load(dir)
	if err != nil {
		return err
	}

	results := make([]packageResult, 0, len(pkgs))
	for _, pkg := range pkgs {
		results = append(results, packageResult{
			path:    pkg.PkgPath,
			metrics: lcom96b.Analyze(pkg.Syntax, pkg.TypesInfo),
		})
	}

	return writePackageReport(out, results)
}
