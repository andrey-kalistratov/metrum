package lcom96b

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestAnalyze_CountsDeclaredOperationsAndData(t *testing.T) {
	// Подготовка.
	files, info := parseAndTypeCheckFixtures(t, "declarations/regular.go", "declarations/generated.go")
	want := Result{
		M: 3,
		A: 9,
	}

	// Действие.
	got := Analyze(files, info)

	// Проверка.
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Analyze() (-want +got):\n%s", diff)
	}
}

func TestAnalyze_CountsDeclarationsWhenMarkerFollowsPackageClause(t *testing.T) {
	// Подготовка.
	files, info := parseAndTypeCheckFixtures(t, "declarations/marker_after_package.go")
	want := Result{
		M: 1,
		A: 1,
		E: 1,
	}

	// Действие.
	got := Analyze(files, info)

	// Проверка.
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Analyze() (-want +got):\n%s", diff)
	}
}

func TestAnalyze_ScoresReachableDataAccesses(t *testing.T) {
	cases := []struct {
		name        string
		files       []string
		want        Result
		wantScore   float64
		wantDefined bool
	}{
		{
			name:  "recursive diamond shares one data access",
			files: []string{"metric/recursive_helper/demo.go"},
			want: Result{
				M: 1,
				A: 1,
				E: 1,
			},
			wantScore:   0,
			wantDefined: true,
		},
		{
			name:  "same helper contributes to each exported root",
			files: []string{"metric/shared_helper/demo.go"},
			want: Result{
				M: 2,
				A: 1,
				E: 2,
			},
			wantScore:   0,
			wantDefined: true,
		},
		{
			name:  "generated call chain",
			files: []string{"metric/generated_chain/demo.go", "metric/generated_chain/generated.go"},
			want: Result{
				M: 2,
				A: 3,
				E: 3,
			},
			wantScore:   0.5,
			wantDefined: true,
		},
		{
			name:  "no accesses",
			files: []string{"metric/no_accesses/demo.go"},
			want: Result{
				M: 1,
				A: 1,
				E: 0,
			},
			wantScore:   1,
			wantDefined: true,
		},
		{
			name:  "no exported operations",
			files: []string{"metric/no_operations/demo.go"},
			want: Result{
				M: 0,
				A: 1,
				E: 0,
			},
		},
		{
			name:  "no data declarations",
			files: []string{"metric/no_data/demo.go"},
			want: Result{
				M: 1,
				A: 0,
				E: 0,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Подготовка.
			files, info := parseAndTypeCheckFixtures(t, tc.files...)

			// Действие.
			got := Analyze(files, info)
			score, defined := got.Score()

			// Проверка.
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Analyze() (-want +got):\n%s", diff)
			}
			if defined != tc.wantDefined || (defined && score != tc.wantScore) {
				t.Errorf("Score() = %v, %t; want %v, %t", score, defined, tc.wantScore, tc.wantDefined)
			}
		})
	}
}

func parseAndTypeCheckFixtures(t *testing.T, paths ...string) ([]*ast.File, *types.Info) {
	t.Helper()
	fset := token.NewFileSet()
	files := make([]*ast.File, 0, len(paths))
	for _, path := range paths {
		filename := filepath.Join("testdata", path)
		file, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}

	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
		Instances:  make(map[*ast.Ident]types.Instance),
	}
	config := types.Config{Importer: importer.Default()}
	if _, err := config.Check("example.com/demo", fset, files, info); err != nil {
		t.Fatal(err)
	}
	return files, info
}
