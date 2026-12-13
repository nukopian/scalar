// Package docref keeps a package's examples and the Reference section of
// its README, or of another Markdown file with CheckDoc, in step. Each package's tests call it:
//
//	func TestEveryFeatureHasExample(t *testing.T) { docref.CheckExamples(t, groups) }
//	func TestReference(t *testing.T)              { docref.CheckReadme(t, groups) }
//
// CheckExamples fails if an exported function or method of the package has
// no example. CheckReadme fails if the README's Reference section, between
// the markers <!-- reference:start --> and <!-- reference:end -->, isn't
// exactly what the examples generate; run the test with -update to rewrite
// it:
//
//	go test -run TestReference -update
//
// A guide shows examples as recipes, with prose between them: CheckRecipes
// keeps each recipe's code and output in step with its example, and
// CheckCalled fails if an exported function or method isn't called in any
// recipe, so a guide can show every one in use.
package docref

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/doc"
	"go/doc/comment"
	"go/format"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
)

var update = flag.Bool("update", false, "rewrite the Reference section of the docs from the examples")

// Group is a file of examples and the heading they appear under in the
// Reference. A package with a single group can leave Title empty, for a
// Reference without sub-headings.
type Group struct {
	File  string
	Title string
}

const (
	startMarker = "<!-- reference:start -->"
	endMarker   = "<!-- reference:end -->"
)

// CheckExamples fails t for every exported function and method of the
// package in the current directory that has no example in groups.
func CheckExamples(t *testing.T, groups []Group) {
	t.Helper()
	have := map[string]bool{}
	for _, g := range groups {
		exs, _, _ := examples(t, g.File)
		for _, ex := range exs {
			have[ex.Name] = true
		}
	}
	for name := range api(t) {
		if !have[name] {
			t.Errorf("%s has no example: add Example%s to %s", strings.Replace(name, "_", ".", 1), name, groupFiles(groups))
		}
	}
}

// CheckReadme is CheckDoc for the package's README.md.
func CheckReadme(t *testing.T, groups []Group) {
	t.Helper()
	CheckDoc(t, "README.md", groups)
}

// CheckDoc fails t if the Reference section of the Markdown file at path,
// relative to the package directory, isn't what groups' examples generate,
// or rewrites it if the test was run with -update.
func CheckDoc(t *testing.T, path string, groups []Group) {
	t.Helper()
	want := reference(t, groups)
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	start, end := bytes.Index(text, []byte(startMarker)), bytes.Index(text, []byte(endMarker))
	if start < 0 || end < start {
		t.Fatalf("%s needs %s and %s around the Reference section", path, startMarker, endMarker)
	}
	if string(text[start+len(startMarker):end]) == want {
		return
	}
	if !*update {
		t.Fatalf("%s's Reference section is out of date with the examples; run: go test %s -run TestReference -update",
			path, packageArg(t))
	}
	updated := slices.Concat(text[:start+len(startMarker)], []byte(want), text[end:])
	if err := os.WriteFile(path, updated, 0o644); err != nil {
		t.Fatal(err)
	}
}

// api is the exported functions and methods of the package in the current
// directory, as example names spell them ("Atomise", "SV_Substr"), with the
// first sentence of each one's doc comment.
func api(t *testing.T) map[string]string {
	t.Helper()
	paths, _ := filepath.Glob("*.go")
	fset := token.NewFileSet()
	out := map[string]string{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || !fn.Name.IsExported() {
				continue
			}
			name := fn.Name.Name
			if fn.Recv != nil {
				typ := fn.Recv.List[0].Type
				if star, ok := typ.(*ast.StarExpr); ok {
					typ = star.X
				}
				ident, ok := typ.(*ast.Ident)
				if !ok || !ident.IsExported() {
					continue // a method of an unexported type isn't part of the API
				}
				name = ident.Name + "_" + name
			}
			out[name] = new(doc.Package).Synopsis(fn.Doc.Text())
		}
	}
	return out
}

// examples reads the examples in file, in the order they're written.
func examples(t *testing.T, file string) ([]*doc.Example, *token.FileSet, []byte) {
	t.Helper()
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	exs := doc.Examples(f)
	slices.SortStableFunc(exs, func(a, b *doc.Example) int { return int(a.Code.Pos() - b.Code.Pos()) })
	return exs, fset, src
}

// reference builds the Reference section from groups' examples.
func reference(t *testing.T, groups []Group) string {
	docs := api(t)
	var b strings.Builder
	fmt.Fprintf(&b, "\n\nGenerated from the examples in %s, which `go test` runs, so every\n"+
		"example here works and prints what it says. Edit the examples, not this section, then run\n"+
		"`go test %s -run TestReference -update`.\n", groupFiles(groups), packageArg(t))

	titled := len(groups) > 1
	if titled {
		// The headings start "Reference:", so their anchors don't clash with
		// sections of the same names elsewhere in the document.
		b.WriteString("\n")
		for _, g := range groups {
			fmt.Fprintf(&b, "- [%s](#reference-%s)\n", g.Title, strings.ReplaceAll(strings.ToLower(g.Title), " ", "-"))
		}
	}
	level := "###"
	for _, g := range groups {
		if titled {
			fmt.Fprintf(&b, "\n### Reference: %s\n", g.Title)
			level = "####"
		}
		exs, fset, src := examples(t, g.File)
		for _, ex := range exs {
			// In code formatting: some renderers link bare names that look
			// like domains, such as SV.Lc (.lc is Saint Lucia's).
			name := "`" + strings.Replace(ex.Name, "_", ".", 1) + "`"
			if ex.Suffix != "" {
				name += " (" + ex.Suffix + ")"
			}
			// A package-level example, Example or Example_matchTree, names
			// no function: head it in words, "Overview" or "Match tree".
			if ex.Name == "" || strings.HasPrefix(ex.Name, "_") {
				name = words(strings.TrimPrefix(ex.Name, "_"))
			}
			fmt.Fprintf(&b, "\n%s %s\n\n", level, name)
			if synopsis := docs[ex.Name]; synopsis != "" {
				b.WriteString(goName.ReplaceAllString(escapeProse(synopsis), "`$0`") + "\n\n")
			}
			// The example's own doc comment, if it has one, explains it.
			if ex.Doc != "" {
				b.WriteString(escapeProse(string(exampleDoc(ex.Doc))))
				b.WriteString("\n")
			}
			fmt.Fprintf(&b, "```go\n%s```\n", body(fset, src, ex))
			switch out := strings.TrimSpace(ex.Output); {
			case out != "":
				fmt.Fprintf(&b, "\n```\n%s\n```\n", out)
			case !ex.EmptyOutput:
				// No "// Output:" at all: go test compiles it but doesn't
				// run it, so say so; the example's comments say why.
				b.WriteString("\nCompiled with the tests, but not run.\n")
			}
		}
	}
	b.WriteString("\n")
	return b.String()
}

// exampleDoc renders an example's doc comment as Markdown: paragraphs, and
// indented lines as code.
func exampleDoc(text string) []byte {
	var p comment.Parser
	return (&comment.Printer{}).Markdown(p.Parse(text))
}

// words turns an example suffix such as matchTree into a heading, "Match
// tree"; an empty one is "Overview".
func words(suffix string) string {
	if suffix == "" {
		return "Overview"
	}
	var b strings.Builder
	for i, r := range suffix {
		switch {
		case i == 0:
			b.WriteString(strings.ToUpper(string(r)))
		case unicode.IsUpper(r):
			b.WriteString(" " + strings.ToLower(string(r)))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// escapeProse escapes each $ and # in Markdown prose as \$ and \#, leaving
// code spans, fenced blocks, indented code and headings alone. Perl in a
// doc comment is full of both: GitHub, VS Code and others read the text
// between two dollars, as in "my $x = $s", as a LaTeX formula, which
// renders as maths or fails to parse; and some read the #a of $#a as a
// tag. Escaped, each renders as itself.
func escapeProse(md string) string {
	lines := strings.Split(md, "\n")
	fenced := false
	for i, line := range lines {
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
			continue
		}
		if fenced || strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "#") {
			continue
		}
		var b strings.Builder
		inCode := false
		for _, r := range line {
			switch {
			case r == '`':
				inCode = !inCode
			case (r == '$' || r == '#') && !inCode:
				b.WriteByte('\\')
			}
			b.WriteRune(r)
		}
		lines[i] = b.String()
	}
	return strings.Join(lines, "\n")
}

// goName finds a qualified Go name in a doc comment, such as SV.Int or
// json.Marshaler, to put in code formatting, as for the headings.
var goName = regexp.MustCompile(`\b[A-Za-z]\w*\.[A-Z]\w*\b`)

// body is the source of an example's body, as written (comments included),
// without its braces, its "// Output:" block or a level of indentation.
func body(fset *token.FileSet, src []byte, ex *doc.Example) string {
	block, ok := ex.Code.(*ast.BlockStmt)
	if !ok { // a whole-file example's code is its file: see wholeFile
		return ""
	}
	text := string(src[fset.Position(block.Lbrace).Offset+1 : fset.Position(block.Rbrace).Offset])
	if i := strings.Index(text, "\t// Output:"); i >= 0 {
		text = text[:i]
	}
	var out strings.Builder
	for _, line := range strings.Split(strings.Trim(text, "\n"), "\n") {
		out.WriteString(strings.TrimPrefix(line, "\t") + "\n")
	}
	return out.String()
}

// groupFiles names groups' files for a message, such as "example_test.go"
// or "example_sv_test.go, example_av_test.go".
func groupFiles(groups []Group) string {
	names := make([]string, len(groups))
	for i, g := range groups {
		names[i] = "`" + g.File + "`"
	}
	if len(names) > 3 {
		return "`example_*_test.go`"
	}
	return strings.Join(names, ", ")
}

// packageArg is the go test argument for the package in the current
// directory, relative to the module root: "." for the root package, or a
// path such as ./internal/docref.
func packageArg(t *testing.T) string {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for root := dir; ; root = filepath.Dir(root) {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			rel, err := filepath.Rel(root, dir)
			if err != nil {
				t.Fatal(err)
			}
			if rel == "." {
				return "."
			}
			return "./" + filepath.ToSlash(rel)
		}
		if filepath.Dir(root) == root {
			return "."
		}
	}
}

// A recipe is an example shown in a guide: a Markdown file whose prose
// runs between the examples, rather than a section the examples generate.
// The marker <!-- recipe: ExampleTo_pay --> before a ```go block says the
// block is that example's body, and the ``` block after it, if the
// example has output, is its output; <!-- recipe output: ExampleTo_pay -->
// before a ``` block shows only the output, as a guide does when it
// shows where it's going before how. The marker may also name a constant
// or variable declared in files, such as one several examples share, to
// show its declaration; a declaration needn't be shown. After an
// example's blocks comes its whole program, folded away in a <details>
// block, ready to save as main.go and run, so a reader never has to work
// out the imports or find a declaration the example shares.
var (
	recipeCode   = regexp.MustCompile("(?s)<!-- recipe: (\\w+) -->\n(```go\n.*?```\n(?:\n```\n.*?```\n)?(?:\n" + regexp.QuoteMeta(programOpen) + "```go\n.*?```\n" + regexp.QuoteMeta(programClose) + ")?)")
	recipeOutput = regexp.MustCompile("(?s)<!-- recipe output: (\\w+) -->\n(```\n.*?```\n)")
)

// programOpen and programClose fold an example's whole program away.
const (
	programOpen  = "<details>\n<summary>The whole program</summary>\n\n"
	programClose = "\n</details>\n"
)

// CheckRecipes fails t if a recipe in the Markdown file at path isn't
// what its example in files says, or rewrites it if the test was run with
// -update; and if an example in files isn't shown in it, or a marker names
// no example.
func CheckRecipes(t *testing.T, path string, files ...string) {
	t.Helper()
	shown, decls := map[string]string{}, map[string]string{}
	for _, file := range files {
		exs, fset, src := examples(t, file)
		for name, code := range declarations(t, file, src) {
			decls[name] = "```go\n" + code + "```\n"
		}
		whole := wholeFile(t, file, src, exs)
		for _, ex := range exs {
			code := whole
			if code == "" {
				code = body(fset, src, ex)
			}
			shown[exampleFunc(ex)] = recipeBlock(code, ex) + "\n" + programOpen +
				"```go\n" + program(t, file, src, ex) + "```\n" + programClose
		}
	}
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	updated, problems := recipes(string(text), shown, decls)
	for _, p := range problems {
		t.Errorf("%s: %s", path, p)
	}
	if updated == string(text) {
		return
	}
	if !*update {
		t.Fatalf("%s's recipes are out of date with their examples; run: go test %s -run %s -update",
			path, packageArg(t), t.Name())
	}
	if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
}

// wholeFile is a whole-file example's code, as pkg.go.dev shows it: the
// file's declarations after its imports, the example's "// Output:" left
// out. A file is a whole-file example when it has one example and other
// declarations, such as a type with the methods the example calls; for
// any other file, it's "".
func wholeFile(t *testing.T, file string, src []byte, exs []*doc.Example) string {
	t.Helper()
	if len(exs) != 1 {
		return ""
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	start, others := -1, 0
	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			continue
		}
		if start < 0 {
			start = fset.Position(d.Pos()).Offset
			if doc := declDoc(d); doc != nil {
				start = fset.Position(doc.Pos()).Offset
			}
		}
		if fn, ok := d.(*ast.FuncDecl); !ok || !strings.HasPrefix(fn.Name.Name, "Example") {
			others++
		}
	}
	if others == 0 {
		return ""
	}
	text := string(src[start:])
	if i := strings.Index(text, "\t// Output:"); i >= 0 {
		if j := strings.Index(text[i:], "\n}"); j >= 0 {
			text = strings.TrimRight(text[:i], "\n\t ") + text[i+j:]
		}
	}
	return strings.TrimSpace(text) + "\n"
}

// declarations is the source of each constant and variable declared on
// its own at the top of file, by name, without its doc comment.
func declarations(t *testing.T, file string, src []byte) map[string]string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || (g.Tok != token.CONST && g.Tok != token.VAR) || len(g.Specs) != 1 {
			continue
		}
		for _, name := range g.Specs[0].(*ast.ValueSpec).Names {
			out[name.Name] = string(src[fset.Position(g.Pos()).Offset:fset.Position(g.End()).Offset]) + "\n"
		}
	}
	return out
}

// declDoc is a declaration's doc comment, if it has one.
func declDoc(d ast.Decl) *ast.CommentGroup {
	switch d := d.(type) {
	case *ast.FuncDecl:
		return d.Doc
	case *ast.GenDecl:
		return d.Doc
	}
	return nil
}

// recipes is doc with each recipe's blocks as shown and decls say, and
// the problems found: a marker naming no example or declaration, or an
// example no marker names.
func recipes(doc string, shown, decls map[string]string) (string, []string) {
	var problems []string
	used := map[string]bool{}
	replace := func(re *regexp.Regexp, block func(string) string) {
		doc = re.ReplaceAllStringFunc(doc, func(found string) string {
			m := re.FindStringSubmatch(found)
			want, ok := shown[m[1]]
			if !ok {
				want, ok = decls[m[1]]
			}
			if !ok {
				problems = append(problems, fmt.Sprintf("a recipe marker names %s, which isn't an example or a declaration", m[1]))
				return found
			}
			used[m[1]] = true
			return strings.TrimSuffix(found, m[2]) + block(want)
		})
	}
	replace(recipeCode, func(want string) string { return want })
	replace(recipeOutput, func(want string) string {
		want, _, _ = strings.Cut(want, "\n"+programOpen)
		_, out, ok := strings.Cut(want, "```\n\n")
		if !ok {
			return "```\n```\n"
		}
		return out
	})
	var unused []string
	for name := range shown {
		if !used[name] {
			unused = append(unused, name)
		}
	}
	slices.Sort(unused)
	for _, name := range unused {
		problems = append(problems, fmt.Sprintf("%s isn't shown: add <!-- recipe: %s --> before a ```go block", name, name))
	}
	return doc, problems
}

// recipeBlock is an example's body as a ```go block, then its output, if
// it has any, as a ``` block.
func recipeBlock(code string, ex *doc.Example) string {
	block := "```go\n" + code + "```\n"
	if out := strings.TrimSpace(ex.Output); out != "" {
		block += "\n```\n" + out + "\n```\n"
	}
	return block
}

// program is an example as a whole program, as a reader would save it
// in main.go: package main; the imports its code uses, the standard
// library's first; the declarations of its file that it uses, such as a
// constant several examples share, or a type and its methods; and the
// example's body as main, with the example's doc comment.
func program(t *testing.T, file string, src []byte, ex *doc.Example) string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var fn *ast.FuncDecl
	named := map[string]ast.Decl{}          // the file's other declarations, by name
	methods := map[string][]*ast.FuncDecl{} // methods, by their receiver's type
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			switch {
			case d.Name.Name == exampleFunc(ex):
				fn = d
			case d.Recv != nil:
				recv := d.Recv.List[0].Type
				if star, ok := recv.(*ast.StarExpr); ok {
					recv = star.X
				}
				if id, ok := recv.(*ast.Ident); ok {
					methods[id.Name] = append(methods[id.Name], d)
				}
			case !strings.HasPrefix(d.Name.Name, "Example"):
				named[d.Name.Name] = d
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch spec := spec.(type) {
				case *ast.TypeSpec:
					named[spec.Name.Name] = d
				case *ast.ValueSpec:
					for _, name := range spec.Names {
						named[name.Name] = d
					}
				}
			}
		}
	}
	if fn == nil {
		t.Fatalf("%s: no function %s", file, exampleFunc(ex))
	}

	// What the example uses, and what that uses in turn.
	imports := map[string]string{} // name → path
	for _, spec := range f.Imports {
		path := strings.Trim(spec.Path.Value, `"`)
		name := path[strings.LastIndex(path, "/")+1:]
		if spec.Name != nil {
			name = spec.Name.Name
		}
		imports[name] = path
	}
	used, need := map[string]bool{}, map[ast.Decl]bool{}
	var visit func(ast.Node)
	visit = func(n ast.Node) {
		ast.Inspect(n, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				if id, ok := n.X.(*ast.Ident); ok && imports[id.Name] != "" {
					used[imports[id.Name]] = true
				}
			case *ast.Ident:
				if d, ok := named[n.Name]; ok && !need[d] {
					need[d] = true
					visit(d)
					for _, m := range methods[n.Name] {
						need[m] = true
						visit(m)
					}
				}
			}
			return true
		})
	}
	visit(fn.Body)

	var std, others []string
	for path := range used {
		if first, _, _ := strings.Cut(path, "/"); strings.Contains(first, ".") {
			others = append(others, path)
		} else {
			std = append(std, path)
		}
	}
	slices.Sort(std)
	slices.Sort(others)
	var b strings.Builder
	b.WriteString("package main\n\nimport (\n")
	for _, path := range std {
		fmt.Fprintf(&b, "\t%q\n", path)
	}
	if len(std) > 0 && len(others) > 0 {
		b.WriteString("\n")
	}
	for _, path := range others {
		fmt.Fprintf(&b, "\t%q\n", path)
	}
	b.WriteString(")\n\n")
	source := func(n ast.Node, doc *ast.CommentGroup) string {
		start := n.Pos()
		if doc != nil {
			start = doc.Pos()
		}
		return string(src[fset.Position(start).Offset:fset.Position(n.End()).Offset])
	}
	for _, d := range f.Decls { // in the file's order
		if need[d] {
			b.WriteString(source(d, declDoc(d)) + "\n\n")
		}
	}
	if fn.Doc != nil {
		b.WriteString(source(fn.Doc, nil) + "\n")
	}
	code := string(src[fset.Position(fn.Body.Lbrace).Offset+1 : fset.Position(fn.Body.Rbrace).Offset])
	if i := strings.Index(code, "\t// Output:"); i >= 0 {
		code = code[:i]
	}
	b.WriteString("func main() {\n" + strings.Trim(code, "\n") + "\n}\n")
	out, err := format.Source([]byte(b.String()))
	if err != nil {
		t.Fatalf("%s: %s as a program: %v\n%s", file, exampleFunc(ex), err, b.String())
	}
	return string(out)
}

// CheckPrograms fails t if an example in files, as the whole program a
// guide shows, doesn't build: it writes each program to a folder of its
// own under testdata, which go test ignores, and vets them all at once.
func CheckPrograms(t *testing.T, files ...string) {
	t.Helper()
	dir, err := os.MkdirTemp("testdata", "programs-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	args := []string{"vet"}
	for _, file := range files {
		exs, _, src := examples(t, file)
		for _, ex := range exs {
			pkg := filepath.Join(dir, strings.ToLower(exampleFunc(ex)))
			if err := os.Mkdir(pkg, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(pkg, "main.go"), []byte(program(t, file, src, ex)), 0o644); err != nil {
				t.Fatal(err)
			}
			args = append(args, "./"+filepath.ToSlash(pkg))
		}
	}
	if out, err := exec.Command("go", args...).CombinedOutput(); err != nil {
		t.Errorf("the examples' whole programs don't build: %v\n%s", err, out)
	}
}

// exampleFunc is the name of an example's function, such as ExampleTo_pay.
func exampleFunc(ex *doc.Example) string {
	name := "Example" + ex.Name
	if ex.Suffix != "" {
		name += "_" + ex.Suffix
	}
	return name
}

// CheckCalled fails t for every exported function and method of the
// package that no example in files calls, unless it's in notYet; and for
// every name in notYet that one does call, or that isn't in the API, so
// that the list only shrinks. Names are spelled as in examples
// ("Grammar_FindAll"). The examples are type-checked, so a method counts
// only when it's called on its own type: Grammar.Name, say, and not
// WordList.Name.
func CheckCalled(t *testing.T, notYet []string, files ...string) {
	t.Helper()
	apiNames := api(t)
	pkg := packageName(t)
	called := map[string]bool{}
	for name := range calls(t, files) {
		if path, name, ok := strings.Cut(name, "."); ok && path == pkg {
			called[name] = true
		}
	}
	waiting := map[string]bool{}
	for _, name := range notYet {
		waiting[name] = true
		switch _, ok := apiNames[name]; {
		case !ok:
			t.Errorf("%s is listed as not yet called, but isn't in the API", name)
		case called[name]:
			t.Errorf("%s is called in %s now: take it off the list", strings.Replace(name, "_", ".", 1), strings.Join(files, ", "))
		}
	}
	var missing []string
	for name := range apiNames {
		if !called[name] && !waiting[name] {
			missing = append(missing, name)
		}
	}
	slices.Sort(missing)
	for _, name := range missing {
		t.Errorf("%s isn't called in any example in %s", strings.Replace(name, "_", ".", 1), strings.Join(files, ", "))
	}
}

// calls is the functions and methods the examples in files call, as
// "pkg.Func" or "pkg.Type_Method", found by type-checking the files. An
// error type the examples name has its Error method counted as called,
// as printing the error calls it through the error interface.
// Errors from other test files the examples don't see are ignored: an
// example that uses one is still checked as far as it can be.
func calls(t *testing.T, files []string) map[string]bool {
	t.Helper()
	fset := token.NewFileSet()
	var parsed []*ast.File
	for _, file := range files {
		f, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		parsed = append(parsed, f)
	}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil), Error: func(error) {}}
	conf.Check(parsed[0].Name.Name, fset, parsed, info)
	out := map[string]bool{}
	for _, f := range parsed {
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if tn, ok := info.Uses[sel.Sel].(*types.TypeName); ok && tn.Pkg() != nil {
				if m, _, _ := types.LookupFieldOrMethod(types.NewPointer(tn.Type()), true, tn.Pkg(), "Error"); m != nil {
					out[tn.Pkg().Name()+"."+tn.Name()+"_Error"] = true
				}
				return true
			}
			fn, ok := info.Uses[sel.Sel].(*types.Func)
			if !ok || fn.Pkg() == nil {
				return true
			}
			name := fn.Name()
			if recv := fn.Signature().Recv(); recv != nil {
				typ := recv.Type()
				if ptr, ok := typ.(*types.Pointer); ok {
					typ = ptr.Elem()
				}
				named, ok := typ.(*types.Named)
				if !ok {
					return true // an interface's method
				}
				name = named.Obj().Name() + "_" + name
			}
			out[fn.Pkg().Name()+"."+name] = true
			return true
		})
	}
	return out
}

// packageName is the name of the package in the current directory.
func packageName(t *testing.T) string {
	t.Helper()
	paths, _ := filepath.Glob("*.go")
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.PackageClauseOnly)
		if err != nil {
			t.Fatal(err)
		}
		return f.Name.Name
	}
	t.Fatal("no Go files in the package directory")
	return ""
}
