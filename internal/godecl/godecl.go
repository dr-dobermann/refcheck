// Package godecl names the declaration that a line of a Go file belongs to
// (SRD-001, §3.5).
package godecl

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
)

// File holds the declarations of a Go file.
type File struct {
	// spans do not overlap, except that the one of a group follows those of
	// its declarations and covers them.
	spans []span
}

// span is a range of lines with one name.
type span struct {
	name        string
	first, last int
}

// Parse reads the declarations. A file that Go cannot parse has none.
func Parse(src []byte) *File {
	set := token.NewFileSet()

	parsed, err := parser.ParseFile(set, "", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return &File{}
	}

	c := collector{set: set, file: &File{}}
	c.add("package "+parsed.Name.Name, parsed.Doc, parsed.Package, parsed.Name.End())

	for _, d := range parsed.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			c.add(funcName(d), d.Doc, d.Pos(), d.End())
		case *ast.GenDecl:
			c.addGeneral(d)
		}
	}

	return c.file
}

// Name returns the notation of the declaration at the line, from 1: "func
// Retry". It is empty if the line belongs to no declaration.
func (f *File) Name(line int) (string, error) {
	switch {
	case f == nil:
		return "", errors.New("File.Name: nil file")
	case line < 1:
		return "", fmt.Errorf("File.Name: invalid line %d", line)
	}

	for _, s := range f.spans {
		if s.first <= line && line <= s.last {
			return s.name, nil
		}
	}

	return "", nil
}

// collector collects the declarations of one file.
type collector struct {
	set  *token.FileSet
	file *File
}

// add adds a declaration with its doc comment.
func (c collector) add(name string, doc *ast.CommentGroup, from, to token.Pos) {
	if doc != nil {
		from = doc.Pos()
	}

	c.file.spans = append(c.file.spans, span{name: name, first: c.line(from), last: c.line(to)})
}

// line returns the line of the file. Directives "//line" do not count: they
// name lines of another file.
func (c collector) line(pos token.Pos) int {
	return c.set.PositionFor(pos, false).Line
}

// addGeneral adds a declaration with the word const, type or var, or a group
// of them.
func (c collector) addGeneral(d *ast.GenDecl) {
	if d.Tok == token.IMPORT || len(d.Specs) == 0 {
		return
	}

	word := d.Tok.String() + " "

	if !d.Lparen.IsValid() {
		names, _ := specNames(d.Specs[0])
		c.add(word+strings.Join(names, ", "), d.Doc, d.Pos(), d.End())

		return
	}

	for _, s := range d.Specs {
		names, doc := specNames(s)
		c.add(word+strings.Join(names, ", "), doc, s.Pos(), s.End())
	}

	names, _ := specNames(d.Specs[0])
	c.add(word+names[0]+", …", d.Doc, d.Pos(), d.End())
}

// specNames returns the names that one declaration of a group introduces, and
// its doc comment.
func specNames(s ast.Spec) ([]string, *ast.CommentGroup) {
	if t, ok := s.(*ast.TypeSpec); ok {
		return []string{t.Name.Name}, t.Doc
	}

	v, ok := s.(*ast.ValueSpec)
	if !ok {
		return []string{""}, nil
	}

	names := make([]string, len(v.Names))
	for i, n := range v.Names {
		names[i] = n.Name
	}

	return names, v.Doc
}

// funcName returns "func Retry" or "func (Store) Retry".
func funcName(d *ast.FuncDecl) string {
	if d.Recv == nil || len(d.Recv.List) == 0 {
		return "func " + d.Name.Name
	}

	return "func (" + typeName(d.Recv.List[0].Type) + ") " + d.Name.Name
}

// typeName returns the name of a receiver type without the pointer and the
// type parameters.
func typeName(e ast.Expr) string {
	for {
		switch t := e.(type) {
		case *ast.StarExpr:
			e = t.X
		case *ast.ParenExpr:
			e = t.X
		case *ast.IndexExpr:
			e = t.X
		case *ast.IndexListExpr:
			e = t.X
		case *ast.Ident:
			return t.Name
		default:
			return ""
		}
	}
}
