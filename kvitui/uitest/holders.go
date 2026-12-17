package uitest

import (
	"go/ast"
	"go/token"
	"slices"
	"strings"
)

// held is a type a name holds, as far as the source says without type
// checking: the type's name without its package, reached by indexing or
// ranging over the value lists times, so a []*kvitui.Button holds Button
// after one. An empty name is a type the source does not say.
type held struct {
	name  string
	lists int
}

// holders is what the names of a package hold: the type of each struct
// field, by the field's name across all the package's structs, and of each
// package-level variable, and while one declaration is read, its parameters
// and variables. A name holds one type per declaration of it, so a field
// declared in two structs, or a variable declared twice in one function,
// may hold two.
type holders struct {
	fields, vars, local map[string][]held
}

// packageHolders reads what the struct fields and package-level variables
// of a package's files hold.
func packageHolders(files []*ast.File) *holders {
	h := &holders{fields: map[string][]held{}, vars: map[string][]held{}}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			st, ok := n.(*ast.StructType)
			if !ok {
				return true
			}
			for _, field := range st.Fields.List {
				t := heldType(field.Type)
				if len(field.Names) == 0 && t.name != "" {
					// An embedded field is named for its type.
					h.fields[t.name] = append(h.fields[t.name], t)
				}
				for _, name := range field.Names {
					h.fields[name.Name] = append(h.fields[name.Name], t)
				}
			}
			return true
		})
	}
	for _, f := range files {
		for _, d := range f.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.VAR {
				for _, s := range g.Specs {
					h.bindSpec(h.vars, s.(*ast.ValueSpec))
				}
			}
		}
	}
	return h
}

// readLocals reads what the parameters and variables declared in one of a
// file's top-level declarations hold, in the order they are written, so a
// variable made from another is known when the other was declared first.
// Every function in the declaration, the closures included, shares one
// list of names.
func (h *holders) readLocals(decl ast.Decl) {
	h.local = map[string][]held{}
	params := func(fl *ast.FieldList) {
		if fl == nil {
			return
		}
		for _, field := range fl.List {
			t := heldType(field.Type)
			for _, name := range field.Names {
				h.local[name.Name] = append(h.local[name.Name], t)
			}
		}
	}
	if fd, ok := decl.(*ast.FuncDecl); ok {
		params(fd.Recv)
		params(fd.Type.Params)
		params(fd.Type.Results)
	}
	ast.Inspect(decl, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.FuncLit:
			params(v.Type.Params)
			params(v.Type.Results)
		case *ast.ValueSpec:
			h.bindSpec(h.local, v)
		case *ast.AssignStmt:
			if v.Tok != token.DEFINE {
				return true
			}
			for i, l := range v.Lhs {
				id, ok := l.(*ast.Ident)
				if !ok || id.Name == "_" {
					continue
				}
				t := []held{{}}
				switch {
				case len(v.Rhs) == len(v.Lhs):
					t = h.of(v.Rhs[i])
				case i == 0 && len(v.Rhs) == 1:
					// b, ok := p.(*kvitui.Button) and b, ok := buttons[key].
					switch v.Rhs[0].(type) {
					case *ast.TypeAssertExpr, *ast.IndexExpr:
						t = h.of(v.Rhs[0])
					}
				}
				h.local[id.Name] = append(h.local[id.Name], t...)
			}
		case *ast.RangeStmt:
			if v.Tok != token.DEFINE {
				return true
			}
			if id, ok := v.Key.(*ast.Ident); ok && id.Name != "_" {
				h.local[id.Name] = append(h.local[id.Name], held{})
			}
			if id, ok := v.Value.(*ast.Ident); ok && id.Name != "_" {
				h.local[id.Name] = append(h.local[id.Name], indexed(h.of(v.X))...)
			}
		}
		return true
	})
}

// bindSpec records what the names of a var declaration hold: its type when
// written, or what each value is.
func (h *holders) bindSpec(into map[string][]held, s *ast.ValueSpec) {
	for i, name := range s.Names {
		if name.Name == "_" {
			continue
		}
		switch {
		case s.Type != nil:
			into[name.Name] = append(into[name.Name], heldType(s.Type))
		case len(s.Values) == len(s.Names):
			into[name.Name] = append(into[name.Name], h.of(s.Values[i])...)
		default:
			into[name.Name] = append(into[name.Name], held{})
		}
	}
}

// of is what an expression holds: a name's types, a field's types by its
// name, an element of either, what a constructor or a literal makes, or a
// type assertion's type. It holds one unknown type when the source does not
// say.
func (h *holders) of(e ast.Expr) []held {
	switch v := e.(type) {
	case *ast.ParenExpr:
		return h.of(v.X)
	case *ast.StarExpr:
		return h.of(v.X)
	case *ast.UnaryExpr:
		if v.Op == token.AND {
			return h.of(v.X)
		}
	case *ast.Ident:
		if t, ok := h.local[v.Name]; ok {
			return t
		}
		if t, ok := h.vars[v.Name]; ok {
			return t
		}
	case *ast.SelectorExpr:
		if t, ok := h.fields[v.Sel.Name]; ok {
			return t
		}
	case *ast.IndexExpr:
		return indexed(h.of(v.X))
	case *ast.CompositeLit:
		if v.Type != nil {
			return []held{heldType(v.Type)}
		}
	case *ast.TypeAssertExpr:
		if v.Type != nil {
			return []held{heldType(v.Type)}
		}
	case *ast.CallExpr:
		return []held{made(v)}
	}
	return []held{{}}
}

// holds reports whether e holds a value whose field is listed for its type
// in one of the tables: e has at least one type, every one of them is
// known, and each lists the field. A name that holds a Button in one
// function and a Field in another is read in each function apart, while one
// that holds both in the same function, or a field declared with both types
// in two structs, is read only as far as both types list the field.
func (h *holders) holds(e ast.Expr, field string, tables ...map[string][]string) bool {
	types := h.of(e)
	for _, t := range types {
		if t.name == "" || t.lists != 0 || !listed(t.name, field, tables) {
			return false
		}
	}
	return len(types) > 0
}

// listed reports whether one of the tables lists the field for the type.
func listed(typeName, field string, tables []map[string][]string) bool {
	for _, table := range tables {
		if slices.Contains(table[typeName], field) {
			return true
		}
	}
	return false
}

// indexed are the types an element of a list of the types holds.
func indexed(types []held) []held {
	out := make([]held, 0, len(types))
	for _, t := range types {
		if t.lists == 0 {
			out = append(out, held{})
			continue
		}
		out = append(out, held{t.name, t.lists - 1})
	}
	return out
}

// heldType is what a value of a written type holds.
func heldType(t ast.Expr) held {
	lists := 0
	for {
		switch v := t.(type) {
		case *ast.StarExpr:
			t = v.X
		case *ast.ParenExpr:
			t = v.X
		case *ast.ArrayType:
			t, lists = v.Elt, lists+1
		case *ast.MapType:
			t, lists = v.Value, lists+1
		case *ast.Ident:
			return held{v.Name, lists}
		case *ast.SelectorExpr:
			return held{v.Sel.Name, lists}
		default:
			return held{}
		}
	}
}

// commandMakers are the constructors that make a control from a command,
// named for the control: NewCommandButton makes a Button.
var commandMakers = map[string]string{
	"NewCommandButton":     "Button",
	"NewCommandIconButton": "IconButton",
}

// made is the type a constructor makes, read from its name: NewButton
// makes a Button, as kvit-ui's constructors are named. A call to any other
// function makes a type the source does not say.
func made(call *ast.CallExpr) held {
	name := ""
	switch fn := call.Fun.(type) {
	case *ast.SelectorExpr:
		name = fn.Sel.Name
	case *ast.Ident:
		name = fn.Name
	}
	if t, ok := commandMakers[name]; ok {
		return held{name: t}
	}
	if t, ok := strings.CutPrefix(name, "New"); ok && t != "" {
		return held{name: t}
	}
	return held{}
}
