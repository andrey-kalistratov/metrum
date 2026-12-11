package lcom96b

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestScanFunctionBody_RecordsCallsAndDataAccesses(t *testing.T) {
	// Подготовка.
	files, info := parseAndTypeCheckFixtures(t, "calls/regular.go", "calls/generated.go")
	decls := collectDeclarations(files, info)

	type effects struct {
		Calls    []string
		Accesses []string
	}
	want := map[string]effects{
		"Direct":  {Calls: []string{"save"}},
		"Generic": {Calls: []string{"helper"}},
		"Promoted": {
			Calls:    []string{"reset"},
			Accesses: []string{"Options"},
		},
		"CallMethodExpression": {
			Calls:    []string{"reset"},
			Accesses: []string{"Options"},
		},
		"ReturnMethodExpression": {},
		"Interface":              {Accesses: []string{"repo", "timeout"}},
		"Value":                  {Accesses: []string{"argument", "callback"}},
		"Closure": {
			Calls:    []string{"helper"},
			Accesses: []string{"timeout"},
		},
		"LenWithCall":   {Calls: []string{"makeArray"}},
		"RangeWithCall": {Calls: []string{"makeArray"}},
		"RangeIterator": {Calls: []string{"iterate"}},
		"Run":           {Calls: []string{"Generated"}},
		"Generated": {
			Calls:    []string{"save"},
			Accesses: []string{"cfg"},
		},
	}

	// Действие.
	got := make(map[string]effects)
	for function, body := range decls.bodies {
		if _, check := want[function.Name()]; !check {
			continue
		}
		result := scanFunctionBody(body, info, decls)

		var effect effects
		for callee := range result.calls {
			effect.Calls = append(effect.Calls, callee.Name())
		}
		for data := range result.accesses {
			effect.Accesses = append(effect.Accesses, data.Name())
		}
		slices.Sort(effect.Calls)
		slices.Sort(effect.Accesses)
		got[function.Name()] = effect
	}

	// Проверка.
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("body effects (-want +got):\n%s", diff)
	}
}
