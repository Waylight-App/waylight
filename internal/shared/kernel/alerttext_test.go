package kernel

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestRenderInEnglishAndGerman(t *testing.T) {
	text := NewAlertText("Cancel by {deadlineDate} to end the contract on {endDate}.",
		"deadlineDate", AlertDate(time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)), "endDate", "2027-01-14")
	if got := RenderAlertText(text, "en"); got != "Cancel by Dec 15, 2026 to end the contract on Jan 14, 2027." {
		t.Fatalf("en: %q", got)
	}
	if got := RenderAlertText(text, ""); got != "Cancel by Dec 15, 2026 to end the contract on Jan 14, 2027." {
		t.Fatalf("browser language: %q", got)
	}
	if got := RenderAlertText(text, LanguageGerman); got != "Bis 15.12.2026 kündigen, damit der Vertrag am 14.1.2027 endet." {
		t.Fatalf("de: %q", got)
	}
}

func TestEmptyVerbatimIsNoText(t *testing.T) {
	if v := VerbatimText(""); v.Template != "" || v.Params != nil || RenderAlertText(VerbatimText(""), LanguageGerman) != "" {
		t.Fatal("an empty verbatim text renders something")
	}
}

func TestVerbatimKeepsUserText(t *testing.T) {
	for _, lang := range []string{"en", LanguageGerman} {
		if got := RenderAlertText(VerbatimText("Pay {rent} today"), lang); got != "Pay {rent} today" {
			t.Fatalf("%s: %q", lang, got)
		}
	}
}

// TestEveryTemplateHasAGermanEntry walks the Go sources for calls of New and
// checks that each template is a string literal with a LanguageGerman translation.
func TestEveryTemplateHasAGermanEntry(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	found := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "node_modules" || d.Name() == "web" || strings.HasPrefix(d.Name(), ".")) && path != root {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "NewAlertText" {
				return true
			}
			if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "kernel" {
				return true
			}
			lit, ok := call.Args[0].(*ast.BasicLit)
			if !ok {
				t.Errorf("%s: the template of kernel.NewAlertText is not a string literal", path)
				return true
			}
			template, _ := strconv.Unquote(lit.Value)
			if _, ok := germanAlerts[template]; !ok {
				t.Errorf("%s: no LanguageGerman entry for %q", path, template)
			}
			found++
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found == 0 {
		t.Fatal("no call of kernel.NewAlertText found")
	}
}
