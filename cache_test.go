package scalar

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
	"unsafe"
	"weak"
)

func TestBoundedCache(t *testing.T) {
	c := boundedCache[string, int]{limit: 3}
	for i := range 3 {
		c.store(fmt.Sprint(i), i)
	}
	if v, ok := c.load("2"); !ok || v != 2 {
		t.Fatal("entries up to the limit should stay")
	}
	c.store("3", 3) // one more: it starts again, with just this one
	if _, ok := c.load("0"); ok {
		t.Error("passing the limit should empty the cache")
	}
	if v, ok := c.load("3"); !ok || v != 3 || c.n.Load() != 1 {
		t.Errorf("the entry that passed the limit should be kept: %v %v, n=%d", v, ok, c.n.Load())
	}
	if got := c.store("3", 99); got != 3 {
		t.Error("store should return the value already there")
	}

	// Many goroutines at once: never more than the limit, give or take
	// those mid-store.
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 1000 {
				c.store(fmt.Sprint(g, "-", i), i)
			}
		})
	}
	wg.Wait()
	n := 0
	c.m.Range(func(_, _ any) bool { n++; return true })
	if n > 3+8 {
		t.Errorf("%d entries, with a limit of 3", n)
	}
}

// Paths, patterns and templates built from data don't make the caches grow
// without end.
func TestCachesAreBounded(t *testing.T) {
	doc := Hash()
	s := Value("x")
	for i := range cacheLimit + 10 {
		doc.Interpolate(fmt.Sprintf("$k%d", i))
		Value(doc).At(fmt.Sprintf("k%d", i))
		s.M(fmt.Sprintf("x%d?", i))
	}
	for name, n := range map[string]int64{"At": atCache.n.Load(), "Interpolate": templateCache.n.Load(), "regex": regexCache.n.Load()} {
		if n > cacheLimit {
			t.Errorf("%s's cache has %d entries, over the limit of %d", name, n, cacheLimit)
		}
	}
}

// A path, pattern or template cut from a long text shares its memory, so a
// cache that kept it as it came would keep the whole text. Each text here is
// let go once what was cut from it has been used, and has to be freed.
func TestCachesKeepNoText(t *testing.T) {
	doc, err := FromJSON([]byte(`{"mag": 6.4, "place": {"name": "Ridgecrest"}}`))
	if err != nil {
		t.Fatal(err)
	}
	place := Value("Ridgecrest")
	for _, c := range []struct {
		name, cut string
		use       func(string) bool
	}{
		{"At", "place.name", func(p string) bool { return doc.At(p).Str() == "Ridgecrest" }},
		{"At, braces", "{place}{name}", func(p string) bool { return doc.At(p).Str() == "Ridgecrest" }},
		{"Find", "$.place.name", func(p string) bool { return doc.Find(p).Length() == 1 }},
		{"Find, a filter", "$[?(@.name == 'Ridgecrest')]", func(p string) bool { return doc.Find(p).Length() == 1 }},
		{"Interpolate", "at $place{name}", func(p string) bool { return doc.Interpolate(p) == "at Ridgecrest" }},
		{"M", "^Ridge(?<rest>.+)", func(p string) bool { return place.M(p).Length() > 0 }},
		{"Linear", "^Ridge(?<rest>\\w+)", func(p string) bool { _, err := CompileWith(Linear, p); return err == nil }},
		{"a pattern Linear can't run", "(R)idge(?!\\1)", func(p string) bool { _, err := CompileWith(Linear, p); return err != nil }},
		{"search's pattern", "R.dge", func(p string) bool { re, ok := iRegexp(p, false); return ok && re.MatchString("Ridgecrest") }},
	} {
		t.Run(c.name, func(t *testing.T) {
			text := func() weak.Pointer[byte] {
				b := []byte(c.cut + strings.Repeat(" ", 1<<16))
				if !c.use(unsafe.String(&b[0], len(c.cut))) {
					t.Fatalf("%q didn't do what it should", c.cut)
				}
				return weak.Make(&b[0])
			}
			for _, cache := range []interface{ clear() }{&atCache, &pathCache, &templateCache, &regexCache, &linearCache, &iRegexps} {
				cache.clear()
			}
			w := text()
			runtime.GC()
			if w.Value() != nil {
				t.Errorf("%q is cached with the text it was cut from", c.cut)
			}
		})
	}
}

func (c *boundedCache[K, V]) clear() { c.m.Clear(); c.n.Store(0) }
