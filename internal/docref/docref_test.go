package docref

import (
	"os"
	"path/filepath"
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
	got, problems := recipes(doc, shown)
	if got != want {
		t.Errorf("recipes:\n%s\nwant:\n%s", got, want)
	}
	if len(problems) != 0 {
		t.Errorf("problems: %q", problems)
	}

	_, problems = recipes("<!-- recipe: ExampleC -->\n```go\nc()\n```\n", shown)
	if len(problems) != 3 { // ExampleC isn't an example; A and B aren't shown
		t.Errorf("problems: %q", problems)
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
