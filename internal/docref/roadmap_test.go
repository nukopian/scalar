package docref

import (
	"strings"
	"testing"
)

const goodRoadmap = `---
last-id: 2026-0009
---

# Roadmap

- **speed:** being quick;
- **learning:** being easy to pick up.

## Now

### 2026-0004. Under way

**Serves:** speed

**Priority:** M (4)

**Size:** M (3)

See its [record](2026-0004-under-way.md).

## High priority

### 2026-0005. First

**Serves:** speed, learning

**Priority:** H (1)

**Size:** S (2)

### 2026-0003. Second

**Serves:** speed

**Priority:** H (2)

**Size:** L (5)

**Depends on:** 2026-0004 and
2026-0005

### 2026-0008. Third

**Serves:** speed

**Priority:** H (2)

**Size:** XS (1)

## Medium priority

Nothing.

## Low priority

Nothing.

## Ideas

### 2026-0007. Perhaps, and wanted more

**Added:** 2026-12-03

**Priority:** L (8)

**Size:** M (3)

### 2026-0006. Perhaps

**Added:** 2026-12-01

**Size:** M (3)

### 2026-0009. Perhaps not

**Added:** 2026-12-02

**Size:** M (3)
`

// Each fault CheckRoadmap is there to find is found when it's planted.
func TestRoadmapFaults(t *testing.T) {
	const readme = "- [Under way](2026-0004-under-way.md), in progress\n"
	records := []string{"2026-0004-under-way.md"}
	if f := roadmapFaults(goodRoadmap, readme, records); f != nil {
		t.Fatalf("a good roadmap has faults: %q", f)
	}
	for _, tt := range []struct{ old, new, want string }{
		{"last-id: 2026-0009", "last: 2026-0009", "no last-id"},
		{"last-id: 2026-0009", "last-id: 2026-0008", "2026-0009 is past last-id"},
		{"last-id: 2026-0009", "last-id: 2026-0003", "2026-0004-under-way.md is past last-id"},
		{"## Low priority\n\nNothing.\n\n", "", "the groups are"},
		{"## Low priority\n\nNothing.", "## Low priority\n", "Low priority has no items"},
		{"2026-0008. Third", "2026-0005. Third", "2026-0005 is there twice"},
		{"2026-0008. Third", "8. Third", "doesn't open with an id"},
		{"**Priority:** H (1)", "**Priority:** H (4)", "4 is in band M"},
		{"**Priority:** H (1)", "**Priority:** M (4)", "it's in High priority"},
		{"**Priority:** H (1)", "**Priority:** high", "not as in H (1)"},
		{"**Priority:** H (1)", "**Priority:** H (3)", "2026-0003 is out of order"},
		{"2026-0008. Third", "2026-0002. Third", "2026-0002 is out of order"},
		{"**Size:** S (2)", "**Size:** S (3)", "2026-0005's size"},
		{"**Serves:** speed, learning", "**Serves:** speed, sport", `serves "sport"`},
		{"2026-0004 and\n2026-0005", "2026-0008", "2026-0003 comes before 2026-0008"},
		{"2026-0004 and\n2026-0005", "2026-0006", "2026-0003 comes before 2026-0006"},
		{"2026-0004 and\n2026-0005", "2026-0001", "2026-0001, which isn't here"},
		{"(2026-0004-under-way.md)", "(2026-0004-gone.md)", "doesn't link to its change record"},
		{"**Added:** 2026-12-02", "**Added:** 2026-11-02", "2026-0009 is out of order in Ideas"},
		{"**Added:** 2026-12-02", "**Added:** 2026-12-02\n\n**Priority:** L (9)", "2026-0009 is out of order in Ideas"},
		{"**Priority:** L (8)", "**Priority:** M (8)", "8 is in band L"},
		{"**Priority:** L (8)", "**Priority:** low", "not as in L (9)"},
		{"**Added:** 2026-12-02", "", "doesn't say when it was added"},
	} {
		if !strings.Contains(goodRoadmap, tt.old) {
			t.Fatalf("%q isn't there to change", tt.old)
		}
		faults := strings.Join(roadmapFaults(strings.Replace(goodRoadmap, tt.old, tt.new, 1), readme, records), "\n")
		if !strings.Contains(faults, tt.want) {
			t.Errorf("%q for %q: faults %q, want one with %q", tt.new, tt.old, faults, tt.want)
		}
	}
	one := goodRoadmap[strings.Index(goodRoadmap, "### 2026-0004"):strings.Index(goodRoadmap, "## High")]
	crowd := one
	for _, id := range []string{"2026-0001", "2026-0002", "2026-0008"} {
		crowd += strings.Replace(one, "2026-0004. ", id+". ", 1)
	}
	if f := strings.Join(roadmapFaults(strings.Replace(goodRoadmap, one, crowd, 1), readme, records), "\n"); !strings.Contains(f, "Now has 4 items") {
		t.Errorf("four items in Now: %q", f)
	}
	if f := roadmapFaults(goodRoadmap, "", records); len(f) != 1 || !strings.Contains(f[0], "README.md doesn't list") {
		t.Errorf("a record that isn't listed: %q", f)
	}
}
