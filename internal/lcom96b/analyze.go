// Package lcom96b оценивает, как экспортируемые операции Go используют данные пакета.
package lcom96b

import (
	"go/ast"
	"go/types"
	"maps"
)

// Result хранит счётчики операций, данных и пар с обращениями для одного пакета Go.
type Result struct {
	M int
	A int
	E int
}

// Score возвращает LCOM96b и признак определённости оценки.
func (result Result) Score() (float64, bool) {
	if result.M == 0 || result.A == 0 {
		return 0, false
	}

	pairs := float64(result.M) * float64(result.A)
	return 1 - float64(result.E)/pairs, true
}

// Analyze вычисляет счётчики LCOM96b по синтаксическим деревьям и сведениям о типах.
func Analyze(files []*ast.File, info *types.Info) Result {
	decls := collectDeclarations(files, info)
	result := Result{
		M: len(decls.operations),
		A: len(decls.data),
	}

	if result.M == 0 || result.A == 0 {
		return result
	}

	graph := make(map[*types.Func]bodyEffects, len(decls.bodies))
	for function, body := range decls.bodies {
		graph[function] = scanFunctionBody(body, info, decls)
	}

	for _, operation := range decls.operations {
		result.E += countReachableData(operation, graph)
	}

	return result
}

func countReachableData(root *types.Func, graph map[*types.Func]bodyEffects) int {
	visited := map[*types.Func]struct{}{root: {}}
	accesses := make(map[*types.Var]struct{})
	pending := []*types.Func{root}

	for len(pending) > 0 {
		last := len(pending) - 1
		function := pending[last]
		pending = pending[:last]

		effects := graph[function]
		maps.Copy(accesses, effects.accesses)

		for callee := range effects.calls {
			if _, seen := visited[callee]; seen {
				continue
			}
			visited[callee] = struct{}{}
			pending = append(pending, callee)
		}
	}
	return len(accesses)
}
