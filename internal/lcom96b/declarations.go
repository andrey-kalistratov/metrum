package lcom96b

import (
	"go/ast"
	"go/token"
	"go/types"
)

type declarations struct {
	operations []*types.Func
	bodies     map[*types.Func]*ast.BlockStmt
	data       map[*types.Var]struct{}
}

func collectDeclarations(files []*ast.File, info *types.Info) declarations {
	decls := declarations{
		bodies: make(map[*types.Func]*ast.BlockStmt),
		data:   make(map[*types.Var]struct{}),
	}

	for _, file := range files {
		generated := ast.IsGenerated(file)
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				decls.collectFunctionDeclaration(decl, info, generated)
			case *ast.GenDecl:
				if !generated {
					decls.collectDataDeclarations(decl, info)
				}
			}
		}
	}

	return decls
}

func (decls *declarations) collectFunctionDeclaration(decl *ast.FuncDecl, info *types.Info, generated bool) {
	if decl.Recv == nil && decl.Name.Name == "init" {
		return
	}

	function, ok := info.Defs[decl.Name].(*types.Func)
	if !ok {
		return
	}

	if !generated && decl.Name.IsExported() {
		decls.operations = append(decls.operations, function)
	}
	if decl.Body != nil {
		decls.bodies[function] = decl.Body
	}
}

func (decls declarations) collectDataDeclarations(decl *ast.GenDecl, info *types.Info) {
	ast.Inspect(decl, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ValueSpec:
			if decl.Tok == token.VAR {
				for _, name := range node.Names {
					decls.recordDataDeclaration(info.Defs[name])
				}
			}
		case *ast.StructType:
			for _, field := range node.Fields.List {
				if len(field.Names) == 0 {
					decls.recordDataDeclaration(info.Defs[embeddedFieldName(field.Type)])
				}
				for _, name := range field.Names {
					decls.recordDataDeclaration(info.Defs[name])
				}
			}
		}
		return true
	})
}

func (decls declarations) recordDataDeclaration(obj types.Object) {
	if variable, ok := obj.(*types.Var); ok {
		decls.data[variable.Origin()] = struct{}{}
	}
}

func embeddedFieldName(expr ast.Expr) *ast.Ident {
	if pointer, ok := expr.(*ast.StarExpr); ok {
		expr = pointer.X
	}

	switch expr := stripIndexExpr(expr).(type) {
	case *ast.SelectorExpr:
		return expr.Sel
	case *ast.Ident:
		return expr
	default:
		return nil
	}
}

func stripIndexExpr(expr ast.Expr) ast.Expr {
	switch expr := expr.(type) {
	case *ast.IndexExpr:
		return expr.X
	case *ast.IndexListExpr:
		return expr.X
	default:
		return expr
	}
}
