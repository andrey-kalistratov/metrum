package lcom96b

import (
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestAnalyze_CountsDirectAccesses(t *testing.T) {
	cases := []struct {
		name    string
		fixture string
		want    Result
	}{
		{
			name:    "writes and repeated access across instances",
			fixture: "repeated_accesses",
			want: Result{
				M: 1,
				A: 3,
				E: 3,
			},
		},
		{
			name:    "nested and embedded paths",
			fixture: "nested_fields",
			want: Result{
				M: 1,
				A: 5,
				E: 4,
			},
		},
		{
			name:    "address of a whole field",
			fixture: "field_address",
			want: Result{
				M: 1,
				A: 3,
				E: 1,
			},
		},
		{
			name:    "write through local pointer",
			fixture: "pointer_write",
			want: Result{
				M: 1,
				A: 3,
				E: 0,
			},
		},
		{
			name:    "field through pointer",
			fixture: "pointer_field",
			want: Result{
				M: 1,
				A: 3,
				E: 1,
			},
		},
		{
			name:    "keyed literal",
			fixture: "keyed_literal",
			want: Result{
				M: 1,
				A: 2,
				E: 1,
			},
		},
		{
			name:    "positional literal",
			fixture: "positional_literal",
			want: Result{
				M: 1,
				A: 2,
				E: 2,
			},
		},
		{
			name:    "empty literal",
			fixture: "empty_literal",
			want: Result{
				M: 1,
				A: 2,
				E: 0,
			},
		},
		{
			name:    "instantiated fields in implicit pointer literal and selection",
			fixture: "generic_fields",
			want: Result{
				M: 1,
				A: 3,
				E: 2,
			},
		},
		{
			name:    "package initialization",
			fixture: "initialization",
			want: Result{
				M: 1,
				A: 2,
				E: 0,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Подготовка.
			files, info := parseAndTypeCheckFixtures(t, filepath.Join("accesses", tc.fixture, "demo.go"))

			// Действие.
			got := Analyze(files, info)

			// Проверка.
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Analyze() (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnalyze_CountsAccessesInLenAndRange(t *testing.T) {
	cases := []struct {
		name string
		file string
		want int
	}{
		{
			name: "len of array",
			file: "len_array.go",
			want: 0,
		},
		{
			name: "len of array pointer",
			file: "len_array_pointer.go",
			want: 0,
		},
		{
			name: "len of slice",
			file: "len_slice.go",
			want: 1,
		},
		{
			name: "len with receive",
			file: "len_receive.go",
			want: 1,
		},
		{
			name: "shadowed len",
			file: "shadowed_len.go",
			want: 1,
		},
		{
			name: "range over array with index",
			file: "range_array_index.go",
			want: 0,
		},
		{
			name: "range over array pointer with index",
			file: "range_array_pointer_index.go",
			want: 0,
		},
		{
			name: "range over array with elements",
			file: "range_array_elements.go",
			want: 1,
		},
		{
			name: "range with trailing blank",
			file: "range_trailing_blank.go",
			want: 1,
		},
		{
			name: "range over slice",
			file: "range_slice.go",
			want: 1,
		},
		{
			name: "range with receive",
			file: "range_receive.go",
			want: 1,
		},
		{
			name: "range with nonconstant call",
			file: "range_nonconstant_call.go",
			want: 1,
		},
		{
			name: "range with conversion",
			file: "range_conversion.go",
			want: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Подготовка.
			files, info := parseAndTypeCheckFixtures(t, "operand_evaluation/declarations.go", filepath.Join("operand_evaluation", tc.file))

			// Действие.
			got := Analyze(files, info)

			// Проверка.
			if got.E != tc.want {
				t.Errorf("E = %d, want %d", got.E, tc.want)
			}
		})
	}
}
