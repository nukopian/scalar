package scalar

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

// TestChangelogUnreleased: CHANGELOG.md's Unreleased section holds
// either exactly "Nothing yet." or entries, never both and never nothing.
// A release leaves "Nothing yet." under a new Unreleased heading, and the
// first change after it replaces that line (docs/MAINTAINING.md, step 2).
func TestChangelogUnreleased(t *testing.T) {
	data, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	if err := checkUnreleased(string(data)); err != nil {
		t.Error(err)
	}
}

// checkUnreleased says what's wrong with a changelog's Unreleased section.
func checkUnreleased(changelog string) error {
	_, rest, ok := strings.Cut(changelog, "\n## Unreleased\n")
	if !ok {
		return errors.New("CHANGELOG.md has no ## Unreleased heading")
	}
	section, _, _ := strings.Cut(rest, "\n## ")
	section = strings.TrimSpace(section)
	nothing := slices.Contains(strings.Split(section, "\n"), "Nothing yet.") // a line of its own, not quoted in an entry
	entries := strings.HasPrefix(section, "- ") || strings.Contains(section, "\n- ")
	switch {
	case section == "":
		return errors.New(`Unreleased is empty: a release leaves "Nothing yet." under it`)
	case nothing && entries:
		return errors.New(`Unreleased has entries and "Nothing yet.": the first entry replaces that line`)
	case nothing && section != "Nothing yet.":
		return fmt.Errorf("Unreleased holds %q: it's either \"Nothing yet.\" or entries", section)
	case !nothing && !entries:
		return fmt.Errorf("Unreleased holds %q, which isn't entries", section)
	}
	return nil
}

// TestCheckUnreleased: the check passes what a release and a first change
// leave, and catches each way of getting them wrong.
func TestCheckUnreleased(t *testing.T) {
	const head = "# Changes\n\nintro\n\n## Unreleased\n\n"
	const tail = "\n\n## v0.6.0 (2026-10-26)\n\n- a change\n"
	for name, c := range map[string]struct {
		section string
		ok      bool
	}{
		"after a release":         {"Nothing yet.", true},
		"after a first change":    {"- Fixed: something.", true},
		"several changes":         {"- One.\n- Two,\n  wrapped.", true},
		"forgotten at a release":  {"", false},
		"not replaced by a first": {"Nothing yet.\n\n- Fixed: something.", false},
		"something else":          {"Coming soon.", false},
		"an entry quoting it":     {"- Unreleased is never blank: a release leaves `Nothing yet.` under it.", true},
	} {
		err := checkUnreleased(head + c.section + tail)
		if (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := checkUnreleased("# Changes\n\n## v0.6.0\n"); err == nil {
		t.Error("no Unreleased heading: should fail")
	}
}

// TestChangelogUpgrading: each release since v0.6.7, and Unreleased once it
// has entries, ends with what a program that uses scalar has to do.
func TestChangelogUpgrading(t *testing.T) {
	data, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	if err := checkUpgrading(string(data), "v0.6.7"); err != nil {
		t.Error(err)
	}
}

// upgradingKinds are what a line under Upgrading can open with.
var upgradingKinds = []string{"- **Won't compile:** ", "- **Behaves differently:** ", "- **Slower:** "}

// checkUpgrading says what's wrong with the Upgrading parts of a changelog's
// releases, down to the one named last, which needn't have one.
func checkUpgrading(changelog, last string) error {
	for _, release := range strings.Split(changelog, "\n## ")[1:] {
		name, body, _ := strings.Cut(release, "\n")
		if strings.HasPrefix(name, last+" ") {
			return nil
		}
		if strings.TrimSpace(body) == "Nothing yet." {
			continue
		}
		_, part, ok := strings.Cut(body, "\n### Upgrading\n")
		if !ok {
			return fmt.Errorf(`%s has no ### Upgrading: say what a program has to do, or "Nothing to do."`, name)
		}
		if part = strings.TrimSpace(part); part == "Nothing to do." {
			continue
		}
		if !strings.HasPrefix(part, "- ") {
			return fmt.Errorf("%s: Upgrading is neither lines nor \"Nothing to do.\"", name)
		}
		for line := range strings.Lines(part) {
			line = strings.TrimRight(line, "\n")
			opens := func(kind string) bool { return strings.HasPrefix(line, kind) }
			if !strings.HasPrefix(line, "  ") && !slices.ContainsFunc(upgradingKinds, opens) {
				return fmt.Errorf("%s: Upgrading has %q, which doesn't open with one of %q", name, line, upgradingKinds)
			}
		}
	}
	return fmt.Errorf("CHANGELOG.md has no %s", last)
}

// TestCheckUpgrading: the check passes each right way of writing the part,
// and catches each wrong one.
func TestCheckUpgrading(t *testing.T) {
	for name, c := range map[string]struct {
		unreleased string
		ok         bool
	}{
		"nothing yet":     {"Nothing yet.", true},
		"nothing to do":   {"- One.\n\n### Upgrading\n\nNothing to do.", true},
		"each kind":       {"- One.\n\n### Upgrading\n\n- **Won't compile:** a,\n  wrapped.\n- **Behaves differently:** b.\n- **Slower:** c.", true},
		"no part":         {"- One.", false},
		"an empty part":   {"- One.\n\n### Upgrading\n", false},
		"another kind":    {"- One.\n\n### Upgrading\n\n- **Breaking:** a.", false},
		"no kind":         {"- One.\n\n### Upgrading\n\n- a.", false},
		"prose, no lines": {"- One.\n\n### Upgrading\n\nChange a.", false},
	} {
		err := checkUpgrading("# Changes\n\n## Unreleased\n\n"+c.unreleased+"\n\n## v0.6.7 (2026-10-26)\n\n- old\n", "v0.6.7")
		if (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
	if checkUpgrading("# Changes\n\n## Unreleased\n\nNothing yet.\n", "v0.6.7") == nil {
		t.Error("the last release needn't be there")
	}
}
