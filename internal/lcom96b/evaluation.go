package lcom96b

import (
	"go/ast"
	"go/token"
	"go/types"
)

func evaluatesRangeOperand(loop *ast.RangeStmt, info *types.Info) bool {
	if loop.Value != nil {
		blank, ok := loop.Value.(*ast.Ident)
		if !ok || blank.Name != "_" {
			return true
		}
	}

	operand := info.Types[loop.X]
	if operand.Value != nil {
		return false
	}
	_, array := underlyingAfterDereference(operand.Type).(*types.Array)
	return !array || containsRuntimeCallOrReceive(loop.X, info)
}

// containsRuntimeCallOrReceive применяет правило константной длины массива.
// Преобразования типов, константные встроенные вызовы и тела литералов функций не считаются вызовами.
func containsRuntimeCallOrReceive(expr ast.Expr, info *types.Info) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		if found {
			return false
		}
		switch node := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if info.Types[node].Value != nil {
				return false
			}
			found = !info.Types[node.Fun].IsType()
		case *ast.UnaryExpr:
			found = node.Op == token.ARROW
		}
		return !found
	})
	return found
}
