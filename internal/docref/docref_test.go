package docref

import "testing"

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
