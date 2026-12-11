package lcom96b

import (
	"go/ast"
	"go/types"
)

type bodyScanner struct {
	info  *types.Info
	decls declarations
	bodyEffects
}

type bodyEffects struct {
	accesses map[*types.Var]struct{}
	calls    map[*types.Func]struct{}
}

func scanFunctionBody(body *ast.BlockStmt, info *types.Info, decls declarations) bodyEffects {
	scanner := &bodyScanner{
		info:     info,
		decls:    decls,
		accesses: make(map[*types.Var]struct{}),
		calls:    make(map[*types.Func]struct{}),
	}

	ast.Walk(scanner, body)
	return scanner.bodyEffects
}

func (scanner *bodyScanner) Visit(node ast.Node) ast.Visitor {
	switch node := node.(type) {
	case *ast.Ident:
		if variable, ok := scanner.info.Uses[node].(*types.Var); ok && !variable.IsField() {
			scanner.recordDataAccess(variable)
		}
	case *ast.SelectorExpr:
		scanner.visitSelection(node)
	case *ast.CompositeLit:
		scanner.recordStructLiteralWrites(node)
	case *ast.CallExpr:
		if scanner.info.Types[node].Value != nil {
			return nil
		}
		scanner.recordStaticCall(node.Fun)
	case *ast.RangeStmt:
		return scanner.visitRange(node)
	}
	return scanner
}

func (scanner *bodyScanner) visitRange(loop *ast.RangeStmt) ast.Visitor {
	if evaluatesRangeOperand(loop, scanner.info) {
		if _, iterator := scanner.info.TypeOf(loop.X).Underlying().(*types.Signature); iterator {
			scanner.recordStaticCall(loop.X)
		}
		return scanner
	}

	if loop.Key != nil {
		ast.Walk(scanner, loop.Key)
	}
	ast.Walk(scanner, loop.Body)
	return nil
}

func (scanner *bodyScanner) recordStaticCall(callee ast.Expr) {
	var obj types.Object
	switch callee := ast.Unparen(stripIndexExpr(ast.Unparen(callee))).(type) {
	case *ast.Ident:
		obj = scanner.info.Uses[callee]
	case *ast.SelectorExpr:
		selection := scanner.info.Selections[callee]
		if selection != nil && selection.Kind() == types.MethodExpr {
			path := selection.Index()
			scanner.recordFieldPath(selection.Recv(), path[:len(path)-1])
		}
		obj = scanner.info.Uses[callee.Sel]
	}

	if function, ok := obj.(*types.Func); ok {
		origin := function.Origin()
		if _, defined := scanner.decls.bodies[origin]; defined {
			scanner.calls[origin] = struct{}{}
		}
	}
}

func (scanner *bodyScanner) recordDataAccess(variable *types.Var) {
	origin := variable.Origin()
	if _, ok := scanner.decls.data[origin]; ok {
		scanner.accesses[origin] = struct{}{}
	}
}

func (scanner *bodyScanner) visitSelection(expr *ast.SelectorExpr) {
	selection := scanner.info.Selections[expr]
	if selection == nil {
		return
	}

	switch selection.Kind() {
	case types.FieldVal:
		scanner.recordFieldPath(selection.Recv(), selection.Index())
	case types.MethodVal:
		path := selection.Index()
		scanner.recordFieldPath(selection.Recv(), path[:len(path)-1])
	}
}

func (scanner *bodyScanner) recordFieldPath(receiver types.Type, path []int) {
	for _, index := range path {
		//nolint:errcheck // Индексы селектора задают путь по полям структур.
		structure := underlyingAfterDereference(receiver).(*types.Struct)
		field := structure.Field(index)
		scanner.recordDataAccess(field)
		receiver = field.Type()
	}
}

//nolint:errcheck // После типизации ключами литерала структуры служат идентификаторы полей.
func (scanner *bodyScanner) recordStructLiteralWrites(literal *ast.CompositeLit) {
	structure, ok := underlyingAfterDereference(scanner.info.TypeOf(literal)).(*types.Struct)
	if !ok {
		return
	}

	for index, element := range literal.Elts {
		if pair, ok := element.(*ast.KeyValueExpr); ok {
			name := pair.Key.(*ast.Ident)
			scanner.recordDataAccess(scanner.info.Uses[name].(*types.Var))
		} else {
			scanner.recordDataAccess(structure.Field(index))
		}
	}
}

func underlyingAfterDereference(typ types.Type) types.Type {
	underlying := typ.Underlying()
	if pointer, ok := underlying.(*types.Pointer); ok {
		return pointer.Elem().Underlying()
	}
	return underlying
}
