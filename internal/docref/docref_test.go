package docref

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEscapeProse(t *testing.T) {
	for in, want := range map[string]string{
		"my $x = $s":                 `my \$x = \$s`,
		"Perl's $#a = n":             `Perl's \$\#a = n`,
		"as `$x` and $y":             "as `$x` and \\$y", // not in a code span
		"text\n\tindented $code\n":   "text\n\tindented $code\n",
		"```\n$fenced\n```\nafter $": "```\n$fenced\n```\nafter \\$",
		"### A heading\nand # text":  "### A heading\nand \\# text",
		"no specials":                "no specials",
	} {
		if got := escapeProse(in); got != want {
			t.Errorf("escapeProse(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRecipes(t *testing.T) {
	shown := map[string]string{
		"ExampleA":   "```go\na()\n```\n\n```\nout\n```\n",
		"ExampleB_x": "```go\nb()\n```\n",
	}
	doc := "Intro.\n\n<!-- recipe output: ExampleA -->\n```\nold\n```\n\n" +
		"<!-- recipe: ExampleA -->\n```go\nold()\n```\n\n```\nold\n```\n\nThen.\n\n" +
		"<!-- recipe: ExampleB_x -->\n```go\nb()\n```\n\n```\nnot its output\n```\n"
	want := "Intro.\n\n<!-- recipe output: ExampleA -->\n```\nout\n```\n\n" +
		"<!-- recipe: ExampleA -->\n```go\na()\n```\n\n```\nout\n```\n\nThen.\n\n" +
		"<!-- recipe: ExampleB_x -->\n```go\nb()\n```\n"
	got, problems := recipes(doc, shown, nil)
	if got != want {
		t.Errorf("recipes:\n%s\nwant:\n%s", got, want)
	}
	if len(problems) != 0 {
		t.Errorf("problems: %q", problems)
	}

	_, problems = recipes("<!-- recipe: ExampleC -->\n```go\nc()\n```\n", shown, nil)
	if len(problems) != 3 { // ExampleC isn't an example; A and B aren't shown
		t.Errorf("problems: %q", problems)
	}

	// A declaration may be shown, but needn't be.
	decls := map[string]string{"text": "```go\nconst text = \"hi\"\n```\n", "unshown": "```go\nvar unshown int\n```\n"}
	doc = "<!-- recipe: text -->\n```go\nold\n```\n\n<!-- recipe: ExampleA -->\n```go\na()\n```\n\n```\nout\n```\n\n" +
		"<!-- recipe: ExampleB_x -->\n```go\nb()\n```\n"
	got, problems = recipes(doc, shown, decls)
	if !strings.HasPrefix(got, "<!-- recipe: text -->\n```go\nconst text = \"hi\"\n```\n") || len(problems) != 0 {
		t.Errorf("recipes with a declaration:\n%s\nproblems: %q", got, problems)
	}
}

func TestDeclarations(t *testing.T) {
	src := []byte("package p_test\n\n// text is shared.\nconst text = `\nhi`\n\nvar a, b = 1, 2\n\nconst (\n\tx = 1\n\ty = 2\n)\n\nfunc f() {}\n")
	got := declarations(t, "p_test.go", src)
	want := map[string]string{"text": "const text = `\nhi`\n", "a": "var a, b = 1, 2\n", "b": "var a, b = 1, 2\n"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("declarations: %q, want %q", got, want)
	}
}

func TestWholeFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "example_whole_test.go")
	src := "package p_test\n\nimport \"fmt\"\n\n// T says hello.\ntype T struct{}\n\nfunc (T) Hello() { fmt.Println(\"hello\") }\n\nfunc ExampleT_Hello() {\n\tT{}.Hello()\n\t// Output:\n\t// hello\n}\n"
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	exs, _, text := examples(t, file)
	want := "// T says hello.\ntype T struct{}\n\nfunc (T) Hello() { fmt.Println(\"hello\") }\n\nfunc ExampleT_Hello() {\n\tT{}.Hello()\n}\n"
	if got := wholeFile(t, file, text, exs); got != want {
		t.Errorf("wholeFile:\n%s\nwant:\n%s", got, want)
	}

	// One example and nothing else isn't a whole-file example.
	only := "package p_test\n\nfunc ExampleHi() {\n\t// Output:\n}\n"
	if err := os.WriteFile(file, []byte(only), 0o644); err != nil {
		t.Fatal(err)
	}
	exs, _, text = examples(t, file)
	if got := wholeFile(t, file, text, exs); got != "" {
		t.Errorf("wholeFile of a lone example: %q, want \"\"", got)
	}
}

func TestCallsErrorTypes(t *testing.T) {
	file := filepath.Join(t.TempDir(), "example_test.go")
	src := "package p_test\n\nimport (\n\t\"errors\"\n\t\"io/fs\"\n\t\"strings\"\n)\n\nfunc Example() {\n\tvar pe *fs.PathError\n\t_ = errors.As(nil, &pe)\n\t_ = strings.Builder{}\n}\n"
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got := calls(t, []string{file})
	if !got["fs.PathError_Error"] || !got["errors.As"] {
		t.Errorf("calls: %v, want fs.PathError_Error and errors.As", got)
	}
	if got["strings.Builder_String"] {
		t.Errorf("calls counts strings.Builder's String, which isn't an error's Error: %v", got)
	}
}

func TestProgram(t *testing.T) {
	file := filepath.Join(t.TempDir(), "example_prog_test.go")
	src := "package p_test\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\t\"strings\"\n\n\t\"example.com/p\"\n)\n\n" +
		"// shared is used by one example, unused by another.\nconst shared = \"hi\"\n\n" +
		"// T says hello.\ntype T struct{}\n\nfunc (T) Hello() { fmt.Println(strings.ToUpper(shared)) }\n\n" +
		"// Hello, from T.\nfunc ExampleT_Hello() {\n\tT{}.Hello()\n\tp.Do()\n\t// Output:\n\t// HI\n}\n\n" +
		"func ExampleOther() {\n\tfmt.Fprintln(os.Stdout, \"other\")\n\t// Output:\n\t// other\n}\n"
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	exs, _, text := examples(t, file)
	want := map[string]string{
		"ExampleT_Hello": "package main\n\nimport (\n\t\"fmt\"\n\t\"strings\"\n\n\t\"example.com/p\"\n)\n\n" +
			"// shared is used by one example, unused by another.\nconst shared = \"hi\"\n\n" +
			"// T says hello.\ntype T struct{}\n\nfunc (T) Hello() { fmt.Println(strings.ToUpper(shared)) }\n\n" +
			"// Hello, from T.\nfunc main() {\n\tT{}.Hello()\n\tp.Do()\n}\n",
		"ExampleOther": "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n\nfunc main() {\n\tfmt.Fprintln(os.Stdout, \"other\")\n}\n",
	}
	for _, ex := range exs {
		if got := program(t, file, text, ex); got != want[exampleFunc(ex)] {
			t.Errorf("program(%s):\n%s\nwant:\n%s", exampleFunc(ex), got, want[exampleFunc(ex)])
		}
	}
}
