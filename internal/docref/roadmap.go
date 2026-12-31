package docref

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// CheckRoadmap fails if the roadmap in dir, ROADMAP.md, breaks a rule of the
// practice that a test can hold it to
// (https://github.com/nukopian/claude-practice/blob/main/PRACTICE.md#the-roadmap),
// or if a change record in dir isn't in its README.
func CheckRoadmap(t *testing.T, dir string) {
	t.Helper()
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	var records []string
	for _, path := range paths {
		if name := filepath.Base(path); name != "README.md" && name != "ROADMAP.md" {
			records = append(records, name)
		}
	}
	for _, wrong := range roadmapFaults(read("ROADMAP.md"), read("README.md"), records) {
		t.Errorf("%s: %s", dir, wrong)
	}
}

var (
	roadmapGroups = []string{"Now", "High priority", "Medium priority", "Low priority", "Ideas"}
	roadmapBands  = []string{"H", "M", "L"}
	roadmapSizes  = []string{"XS (1)", "S (2)", "M (3)", "L (5)"}

	lastID      = regexp.MustCompile(`(?s)\A---\n(?:.*\n)?last-id: (\d{4}-\d{4})\n(?:.*\n)?---\n`)
	itemHeading = regexp.MustCompile(`^(\d{4}-\d{4})\. \S`)
	itemID      = regexp.MustCompile(`\d{4}-\d{4}`)
	priority    = regexp.MustCompile(`^([HML]) \(([1-9])\)$`)
	addedOn     = regexp.MustCompile(`^\d{4}-\d\d-\d\d$`)
	servesWord  = regexp.MustCompile(`(?m)^- \*\*([^*\n]+):\*\*`)
	recordLink  = regexp.MustCompile(`\]\((\d{4}-\d{4}-[\w.-]+\.md)\)`)
)

// roadmapFaults is what's wrong with a roadmap, given the README beside it and
// the names of the change records there.
func roadmapFaults(roadmap, readme string, records []string) (faults []string) {
	fault := func(format string, args ...any) { faults = append(faults, fmt.Sprintf(format, args...)) }

	last := ""
	if m := lastID.FindStringSubmatch(roadmap); m != nil {
		last = m[1]
	} else {
		fault("ROADMAP.md has no last-id in front matter at its top")
	}
	for _, r := range records {
		if !strings.Contains(readme, "]("+r+")") {
			fault("README.md doesn't list %s", r)
		}
		if id := itemID.FindString(r); id > last {
			fault("%s is past last-id, %s", r, last)
		}
	}

	opening, _, _ := strings.Cut(roadmap, "\n## ")
	var serves []string
	for _, m := range servesWord.FindAllStringSubmatch(opening, -1) {
		serves = append(serves, m[1])
	}

	var groups []string
	place := map[string]int{} // where each item is on the page, from 1
	type waits struct{ id, on string }
	var waiting []waits
	for _, section := range strings.Split(roadmap, "\n## ")[1:] {
		group, body, _ := strings.Cut(section, "\n")
		groups = append(groups, group)
		items := strings.Split("\n"+body, "\n### ")
		if len(items) == 1 && strings.TrimSpace(body) != "Nothing." {
			fault(`%s has no items, and doesn't say "Nothing."`, group)
		}
		if group == "Now" && len(items) > 4 {
			fault("Now has %d items, and three is the most", len(items)-1)
		}
		before := "" // the priority and id of the item before, to sort by
		for _, item := range items[1:] {
			title, text, _ := strings.Cut(item, "\n")
			m := itemHeading.FindStringSubmatch(title)
			if m == nil {
				fault("%q, in %s, doesn't open with an id, as in 2026-0007. Title", title, group)
				continue
			}
			id := m[1]
			if place[id] != 0 {
				fault("%s is there twice", id)
			}
			place[id] = len(place) + 1
			if id > last {
				fault("%s is past last-id, %s", id, last)
			}
			// line is what the item's line called name says.
			line := func(name string) string {
				_, rest, _ := strings.Cut("\n"+text, "\n**"+name+":** ")
				rest, _, _ = strings.Cut(rest, "\n\n")
				return strings.Join(strings.Fields(rest), " ")
			}
			if s := line("Size"); !slices.Contains(roadmapSizes, s) {
				fault("%s's size is %q, and not one of %s", id, s, strings.Join(roadmapSizes, ", "))
			}
			for _, on := range itemID.FindAllString(line("Depends on"), -1) {
				waiting = append(waiting, waits{id, on})
			}
			if group == "Ideas" {
				added := line("Added")
				if !addedOn.MatchString(added) {
					fault("%s, an idea, doesn't say when it was added", id)
				}
				// An idea needn't have a priority. Those that do come first.
				at := "none " + added
				if line("Priority") != "" {
					p := priority.FindStringSubmatch(line("Priority"))
					if p == nil {
						fault("%s's priority is %q, and not as in L (9)", id, line("Priority"))
						continue
					}
					if band := roadmapBands[(int(p[2][0]-'0')-1)/3]; p[1] != band {
						fault("%s's priority is %s, and %s is in band %s", id, p[0], p[2], band)
					}
					at = p[2] + id
				}
				if at < before {
					fault("%s is out of order in Ideas, which goes by priority, and then has those without one, the newest last", id)
				}
				before = at
				continue
			}
			for _, s := range strings.Split(line("Serves"), ",") {
				if s = strings.TrimSpace(s); !slices.Contains(serves, s) {
					fault("%s serves %q, which the opening doesn't have", id, s)
				}
			}
			p := priority.FindStringSubmatch(line("Priority"))
			if p == nil {
				fault("%s's priority is %q, and not as in H (1)", id, line("Priority"))
				continue
			}
			band := (int(p[2][0]-'0') - 1) / 3 // 1 to 3, 4 to 6, 7 to 9
			if p[1] != roadmapBands[band] {
				fault("%s's priority is %s, and %s is in band %s", id, p[0], p[2], roadmapBands[band])
			}
			if group == "Now" {
				if r := recordLink.FindStringSubmatch(text); r == nil || !slices.Contains(records, r[1]) {
					fault("%s is in Now, and doesn't link to its change record", id)
				}
			} else if group != roadmapGroups[band+1] {
				fault("%s's priority is %s, and it's in %s", id, p[0], group)
			}
			if at := p[2] + id; at < before {
				fault("%s is out of order in %s, which goes by priority and then id", id, group)
			} else {
				before = at
			}
		}
	}
	if !slices.Equal(groups, roadmapGroups) {
		fault("the groups are %s, and not %s", strings.Join(groups, ", "), strings.Join(roadmapGroups, ", "))
	}
	for _, w := range waiting {
		if place[w.on] == 0 && !slices.ContainsFunc(records, func(r string) bool { return strings.HasPrefix(r, w.on) }) {
			fault("%s depends on %s, which isn't here or among the records", w.id, w.on)
		} else if place[w.on] > place[w.id] {
			fault("%s comes before %s, which it depends on", w.id, w.on)
		}
	}
	return faults
}
