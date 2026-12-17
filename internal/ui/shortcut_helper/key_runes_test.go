package shortcut_helper

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRunesAreOnlyReadForTypedCharacters checks that the key handlers of the UI only compare the rune of a key event
// (event.Rune() == 'd') where its key is tcell.KeyRune: tcell also sets a rune for keys typed with ctrl (ctrl+d is
// KeyCtrlD with the rune 'd', Backspace on some terminals ctrl+h with 'h'), so ctrl+d opened what d opens, e.g. the
// destroy of a snapshot. The check is in the same condition (key == tcell.KeyRune && ...), an enclosing if or case.
func TestRunesAreOnlyReadForTypedCharacters(t *testing.T) {
	checked := 0
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		fileSet := token.NewFileSet()
		file, err := parser.ParseFile(fileSet, path, nil, 0)
		if err != nil {
			return err
		}
		var stack []ast.Node
		ast.Inspect(file, func(node ast.Node) bool {
			if node == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			stack = append(stack, node)
			if readsRune(node) {
				checked++
				if !onlyForKeyRune(stack) {
					t.Errorf("%s: the rune is read without checking that the key is tcell.KeyRune",
						fileSet.Position(node.Pos()))
				}
			}
			return true
		})
		return nil
	})
	require.NoError(t, err)
	assert.Greater(t, checked, 20, "the key handlers were found")
}

// readsRune returns whether the node compares, switches on or assigns the rune of a key event.
func readsRune(node ast.Node) bool {
	switch node := node.(type) {
	case *ast.BinaryExpr:
		switch node.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			return isRuneCall(node.X) || isRuneCall(node.Y)
		}
	case *ast.SwitchStmt:
		return node.Tag != nil && isRuneCall(node.Tag)
	case *ast.AssignStmt:
		for _, value := range node.Rhs {
			if isRuneCall(value) {
				return true
			}
		}
	}
	return false
}

// isRuneCall returns whether the expression is a call of a method Rune without arguments, e.g. event.Rune().
func isRuneCall(expression ast.Expr) bool {
	call, ok := ast.Unparen(expression).(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	return ok && selector.Sel.Name == "Rune"
}

// onlyForKeyRune returns whether the last node of the stack (its ancestors before it, up to the file) is only
// evaluated for tcell.KeyRune: an operand of && next to such a check, or in the body of an if or case with one.
func onlyForKeyRune(stack []ast.Node) bool {
	for i := len(stack) - 2; i >= 0; i-- {
		child := stack[i+1]
		switch parent := stack[i].(type) {
		case *ast.FuncLit, *ast.FuncDecl:
			return false
		case *ast.BinaryExpr:
			if parent.Op != token.LAND {
				continue
			}
			sibling := parent.X
			if child == parent.X {
				sibling = parent.Y
			}
			if impliesKeyRune(sibling) {
				return true
			}
		case *ast.IfStmt:
			if child == parent.Body && impliesKeyRune(parent.Cond) {
				return true
			}
		case *ast.CaseClause:
			if isCaseExpression(parent, child) {
				continue
			}
			for _, expression := range parent.List {
				if isKeyRune(expression) || impliesKeyRune(expression) {
					return true
				}
			}
		}
	}
	return false
}

// isCaseExpression returns whether node is one of the expressions of the case (not a statement of its body).
func isCaseExpression(clause *ast.CaseClause, node ast.Node) bool {
	for _, expression := range clause.List {
		if expression == node {
			return true
		}
	}
	return false
}

// impliesKeyRune returns whether the condition is only true for tcell.KeyRune: key == tcell.KeyRune, or a && with it.
func impliesKeyRune(condition ast.Expr) bool {
	binary, ok := ast.Unparen(condition).(*ast.BinaryExpr)
	if !ok {
		return false
	}
	switch binary.Op {
	case token.EQL:
		return isKeyRune(binary.X) || isKeyRune(binary.Y)
	case token.LAND:
		return impliesKeyRune(binary.X) || impliesKeyRune(binary.Y)
	}
	return false
}

// isKeyRune returns whether the expression is tcell.KeyRune.
func isKeyRune(expression ast.Expr) bool {
	selector, ok := ast.Unparen(expression).(*ast.SelectorExpr)
	return ok && selector.Sel.Name == "KeyRune"
}
