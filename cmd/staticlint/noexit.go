package main

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const modulePrefix = "github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/"

// noExitAnalyzer запрещает прямой вызов os.Exit в функции main пакета main.
//
// Почему: os.Exit не выполняет defer-функции, не даёт graceful shutdown,
// не закрывает соединения и файлы. В main это особенно опасно — сервер
// завершается аварийно, без возможности корректно освободить ресурсы.
var noExitAnalyzer = &analysis.Analyzer{
	Name: "noexitmain",
	Doc:  "запрещает прямой вызов os.Exit в функции main пакета main",
	Run:  runNoExit,
}

func runNoExit(pass *analysis.Pass) (any, error) {
	// Анализатор применяется только к пакетам main.
	if pass.Pkg.Name() != "main" {
		return nil, nil
	}

	// тестовые бинарники (go test) — не наш код
	if strings.HasSuffix(pass.Pkg.Path(), ".test") {
		return nil, nil
	}

	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			// Ищем функцию main без ресивера (не метод).
			if fn.Recv != nil || fn.Name.Name != "main" {
				continue
			}

			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}

				if !isOsExit(pass.TypesInfo, call.Fun) {
					return true
				}

				pass.Reportf(call.Pos(),
					"прямой вызов os.Exit в main.main запрещён: "+
						"используйте return с кодом ошибки или log.Fatal через обёртку")
				return true
			})
		}
	}

	return nil, nil
}

// isOsExit определяет, что выражение fun ссылается именно на os.Exit.
// Работает для:
//   - os.Exit(...) — *ast.SelectorExpr;
//   - Exit(...)    — *ast.Ident (точечный импорт import . "os").
//
// Не срабатывает при затенении: если os — локальная переменная или
// метод локального типа, TypesInfo вернёт не *types.Func из пакета "os".
func isOsExit(info *types.Info, fun ast.Expr) bool {
	// Точечный импорт: fun — *ast.Ident("Exit").
	if ident, ok := fun.(*ast.Ident); ok {
		return isOsExitFunc(info.Uses[ident])
	}

	// Квалифицированный вызов: fun — *ast.SelectorExpr (os.Exit).
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	// Проверяем, что sel.Sel ссылается на os.Exit.
	if !isOsExitFunc(info.Uses[sel.Sel]) {
		return false
	}

	// Дополнительно: убеждаемся, что sel.X — имя пакета "os",
	// а не локальная переменная с методом Exit.
	xIdent, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	pkgName, ok := info.Uses[xIdent]
	if !ok {
		return false
	}
	if _, isPkg := pkgName.(*types.PkgName); !isPkg {
		return false
	}

	return true
}

// isOsExitFunc проверяет, что объект — функция Exit из пакета "os".
func isOsExitFunc(obj types.Object) bool {
	if obj == nil {
		return false
	}
	fn, ok := obj.(*types.Func)
	if !ok {
		return false
	}
	return fn.Pkg() != nil && fn.Pkg().Path() == "os" && fn.Name() == "Exit"
}
