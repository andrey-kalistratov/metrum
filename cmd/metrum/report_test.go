package main

import (
	"bytes"
	"testing"

	"github.com/andrey-kalistratov/metrum/internal/lcom96b"
)

func TestWritePackageReport_SortsAndAlignsColumns(t *testing.T) {
	// Подготовка.
	results := []packageResult{
		{
			path: "example.com/bookshop/orders",
			metrics: lcom96b.Result{
				M: 2,
				A: 2,
				E: 3,
			},
		},
		{
			path: "example.com/bookshop/catalog",
			metrics: lcom96b.Result{
				M: 1,
				A: 3,
				E: 1,
			},
		},
	}
	want := readExpectedReport(t, "examples/bookshop")
	var output bytes.Buffer

	// Действие.
	err := writePackageReport(&output, results)

	// Проверка.
	if err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != want {
		t.Errorf("report = %q, want %q", got, want)
	}
}

func TestFormatLCOM96b(t *testing.T) {
	cases := []struct {
		name    string
		score   float64
		defined bool
		want    string
	}{
		{name: "rounds to four decimal places", score: 0.123456, defined: true, want: "0.1235"},
		{name: "omits trailing zeros", score: 0.5, defined: true, want: "0.5"},
		{name: "rounds to zero", score: 0.00001, defined: true, want: "0"},
		{name: "undefined", defined: false, want: "undefined"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Действие.
			got := formatLCOM96b(tc.score, tc.defined)

			// Проверка.
			if got != tc.want {
				t.Errorf("formatLCOM96b() = %q, want %q", got, tc.want)
			}
		})
	}
}
