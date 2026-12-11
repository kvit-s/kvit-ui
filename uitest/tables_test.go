package uitest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestTheWordingTablesNameKvitUIsWords holds the wording check's tables to
// the components: every type they name is a kvit-ui type whose field of
// that name holds a string, itself or through a type it embeds, and every
// constructor they name takes a string at the place given. A field renamed
// or a constructor changed fails here, rather than leaving the check
// reading nothing.
func TestTheWordingTablesNameKvitUIsWords(t *testing.T) {
	fset := token.NewFileSet()
	paths, err := filepath.Glob(filepath.Join("..", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	strs := map[string]map[string]bool{} // a type's string fields
	embeds := map[string][]string{}      // the types a type embeds
	params := map[string][]bool{}        // a constructor's parameters: whether each is a string
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, path, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			switch v := d.(type) {
			case *ast.GenDecl:
				for _, s := range v.Specs {
					ts, ok := s.(*ast.TypeSpec)
					if !ok {
						continue
					}
					st, ok := ts.Type.(*ast.StructType)
					if !ok {
						continue
					}
					name := ts.Name.Name
					strs[name] = map[string]bool{}
					for _, fl := range st.Fields.List {
						if len(fl.Names) == 0 {
							// Only kvit-ui's own types: one embedded from
							// unison may share a kvit-ui type's name.
							inner := fl.Type
							if star, ok := inner.(*ast.StarExpr); ok {
								inner = star.X
							}
							if id, ok := inner.(*ast.Ident); ok {
								embeds[name] = append(embeds[name], id.Name)
							}
						}
						if id, ok := fl.Type.(*ast.Ident); ok && id.Name == "string" {
							for _, n := range fl.Names {
								strs[name][n.Name] = true
							}
						}
					}
				}
			case *ast.FuncDecl:
				if v.Recv != nil || !strings.HasPrefix(v.Name.Name, "New") {
					continue
				}
				var ps []bool
				for _, fl := range v.Type.Params.List {
					id, ok := fl.Type.(*ast.Ident)
					str := ok && id.Name == "string"
					for range max(1, len(fl.Names)) {
						ps = append(ps, str)
					}
				}
				params[v.Name.Name] = ps
			}
		}
	}
	if len(strs) < 50 {
		t.Fatalf("read only %d struct types from kvit-ui's files", len(strs))
	}
	has := func(typeName, field string) bool {
		seen := map[string]bool{}
		for next := []string{typeName}; len(next) > 0; {
			t := next[0]
			next = next[1:]
			if seen[t] {
				continue
			}
			seen[t] = true
			if strs[t][field] {
				return true
			}
			next = append(next, embeds[t]...)
		}
		return false
	}
	for what, table := range map[string]map[string][]string{
		"commandWords": commandWords, "explanations": explanations, "shownWords": shownWords,
	} {
		for typeName, fields := range table {
			if _, ok := strs[typeName]; !ok {
				t.Errorf("%s names %s, which is no kvit-ui struct", what, typeName)
				continue
			}
			for _, field := range fields {
				if !has(typeName, field) {
					t.Errorf("%s names %s.%s, which is no string field", what, typeName, field)
				}
			}
		}
	}
	calls := map[string][]int{}
	for name, i := range labelCalls {
		calls[name] = append(calls[name], i)
	}
	for name, is := range shownCalls {
		calls[name] = append(calls[name], is...)
	}
	for name, is := range calls {
		ps, ok := params[name]
		if !ok {
			t.Errorf("the wording check names %s, which is no kvit-ui constructor", name)
			continue
		}
		for _, i := range is {
			if i >= len(ps) || !ps[i] {
				t.Errorf("the wording check reads %s's argument %d, which is no string", name, i)
			}
		}
	}
}
