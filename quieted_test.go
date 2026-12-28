package scalar

import (
	"fmt"
	"math"
	"sync"
	"testing"
)

// allQuiet fails unless autovivification is off for s and all it refers to.
func allQuiet(t *testing.T, name string, s *SV) {
	t.Helper()
	seen := map[any]bool{}
	var walk func(s *SV)
	walk = func(s *SV) {
		if s == nil {
			return
		}
		if s.Autovivifies() || s.AutovivifiesDeeply() {
			t.Errorf("%s: a scalar has it on: %s", name, s.Dump())
		}
		switch v := s.v.(type) {
		case *AV:
			if v == nil || seen[v] {
				return
			}
			seen[v] = true
			if !v.quiet() {
				t.Errorf("%s: an array has it on", name)
			}
			for _, e := range v.items {
				walk(e)
			}
		case *HV:
			if v == nil || seen[v] {
				return
			}
			seen[v] = true
			if !v.quiet() {
				t.Errorf("%s: a hash has it on", name)
			}
			for _, e := range v.m {
				walk(e)
			}
		}
	}
	walk(s)
}

// Quieted gives the same data with autovivification off, all the way down,
// and leaves the original, and its setting, as they were.
func TestQuieted(t *testing.T) {
	wide := Hash()
	for i := range 40 { // more than quieter's array holds
		wide.Set(fmt.Sprint("k", i), Hash("n", i, "list", Value(Array(i, Value(Hash("deep", i))))))
	}
	holes := Array(1)
	holes.Set(3, "x")
	big, err := FromJSON([]byte(`{"id": 12345678901234567890, "depth": 0.10000000000000000000001}`))
	if err != nil {
		t.Fatal(err)
	}
	for name, s := range map[string]*SV{
		"undef": {}, "text": Value("CI"), "a number": Value(4.6), "NaN": Value(math.NaN()), "bytes": Value([]byte{0xff, 0}),
		"a hash": Value(Hash("mag", 4.6, "place", nil)), "an array": Value(Array(1, "two")), "empty": Value(Array(Value(Hash()), Value(Array()))),
		"wide": Value(wide), "holes": Value(holes), "digits": big, "a feature": newSubscriptDoc(t),
		"locked": Value(Hash("mag", 4.6, "at", Value(Array(1, 2)))).Lock(), "half off": Value(Hash("a", Value(Hash()))).Autovivify(true, false),
	} {
		before, locked, on, deep := s.Clone(), s.Locked(), s.Autovivifies(), s.AutovivifiesDeeply()
		q := s.Quieted()
		if q == s {
			t.Errorf("%s: the same scalar", name)
		}
		if q.Dump() != before.Dump() || q.Kind() != before.Kind() {
			t.Errorf("%s: gave %s, want %s", name, q.Dump(), before.Dump())
		}
		allQuiet(t, name, q)
		if s.Dump() != before.Dump() || s.Locked() != locked || s.Autovivifies() != on || s.AutovivifiesDeeply() != deep {
			t.Errorf("%s: the original changed", name)
		}
		if q.Locked() {
			t.Errorf("%s: a copy is locked", name)
		}
		if h := s.HV(); s.Ref() == "HASH" && !locked && deep {
			// The two are apart, and reading creates in the original alone.
			q.At("nope.x.y")
			q.HV().Set("new", 1)
			if h.Exists("nope") || h.Exists("new") || q.Exists("nope") {
				t.Errorf("%s: reading or writing the copy", name)
			}
			s.At("nope.x.y")
			if !h.Exists("nope") {
				t.Errorf("%s: the original no longer autovivifies", name)
			}
		}
	}
	var none *SV
	if q := none.Quieted(); q == nil || q.Defined() || q.Autovivifies() {
		t.Error("a nil scalar")
	}
	if v := holes.items[2]; v != nil {
		t.Error("the holes were filled")
	}
	if q := Value(holes).Quieted().AV(); q.items[1] != nil || q.items[2] != nil {
		t.Error("a hole was filled in the copy")
	}
	if got := mustJSON(t, big.Quieted()); got != mustJSON(t, big) {
		t.Errorf("digits lost: %s", got)
	}
}

// What has it off already is shared, however deep it is, and only what
// holds it is copied.
func TestQuietedShares(t *testing.T) {
	table := Hash("CI", Value(Hash("sta", "CLC"))).Autovivify(false)
	if got := Value(table).Quieted().HV(); got != table {
		t.Error("a hash that's quiet was copied")
	}
	list := Array(1).Autovivify(false)
	if got := Value(list).Quieted().AV(); got != list {
		t.Error("an array that's quiet was copied")
	}
	outer := Hash("table", Value(table), "list", Value(list), "own", Value(Hash("a", 1)))
	own := outer.Get("own").HV()
	q := Value(outer).Quieted()
	if q.HV() == outer || q.Get("own").HV() == own {
		t.Error("what has it on was shared")
	}
	if q.Get("table").HV() != table || q.Get("list").AV() != list {
		t.Error("what's quiet inside it was copied")
	}
	// Off for the elements but not below, or below but not for them, isn't quiet.
	for _, set := range [][]bool{{false, true}, {true, false}} {
		h := Hash("a", Value(Hash())).Autovivify(set...)
		if Value(h).Quieted().HV() == h {
			t.Errorf("Autovivify%v was shared", set)
		}
	}
	// A layer at a time, only the new layer is copied.
	inner := Value(Hash("n", 0)).Quieted()
	for i := range 5 {
		next := Value(Hash("n", i+1, "in", inner)).Quieted()
		if next.Get("in").HV() != inner.HV() {
			t.Fatal("an inner layer was copied again")
		}
		inner = next
	}
}

// Data that appears twice, or loops back, keeps its shape.
func TestQuietedShape(t *testing.T) {
	station := Hash("sta", "CLC")
	twice := Array(Value(station), Value(station))
	q := Value(twice).Quieted()
	if q.Get(0).HV() != q.Get(1).HV() || q.Get(0).HV() == station {
		t.Error("a hash that appears twice wasn't copied once")
	}
	many := Array() // more than quieter's array holds, all there twice
	for i := range 40 {
		many.Push(Value(Hash("n", i)))
	}
	many.Push(many)
	q = Value(many).Quieted()
	for i := range 40 {
		if q.Get(i).HV() != q.Get(i+40).HV() {
			t.Fatalf("hash %d, which appears twice, was copied twice", i)
		}
	}
	loop := Hash("mag", 4.6)
	loop.Set("self", Value(loop))
	list := Array(1)
	list.Push(Value(list))
	for name, s := range map[string]*SV{"a hash": Value(loop), "an array": Value(list)} {
		q := s.Quieted()
		allQuiet(t, name, q)
		if name == "a hash" && (q.Get("self").HV() != q.HV() || q.HV() == loop) {
			t.Error("a hash's loop doesn't lead back to the copy")
		}
		if name == "an array" && (q.Get(1).AV() != q.AV() || q.AV() == list) {
			t.Error("an array's loop doesn't lead back to the copy")
		}
	}
}

// Quieting one value from several goroutines, and storing what's quiet in
// data that is, only read it. The race detector does the checking.
func TestQuietedConcurrently(t *testing.T) {
	doc := newSubscriptDoc(t)
	table := Hash("CI", Value(Hash("sta", "CLC")), "NC", Value(Array(1, 2))).Autovivify(false)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 50 {
				doc.Quieted().At("nope.x")
				q := Value(table).Quieted()
				q.At("CI.nope.x")
				h, a := Hash().Autovivify(false), Array().Autovivify(false)
				h.Set("t", table)
				h.Get("u").Set(table)
				h.Get("v").Set(table.Get("NC"))
				a.Push(q)
			}
		})
	}
	wg.Wait()
}

// A part of what's off that has been turned back on stays on when the whole
// is stored, as nothing below what's off is looked at.
func TestStoreLeavesQuietAlone(t *testing.T) {
	for name, store := range map[string]func(to *SV, v *SV){
		"Set":  func(to, v *SV) { to.HV().Set("q", v) },
		"Get":  func(to, v *SV) { to.Get("q").Set(v) },
		"Push": func(to, v *SV) { to.Get("q").AV().Push(v) },
	} {
		inner := Hash("a", Value(Hash()))
		quake := Value(inner).Autovivify(false)
		inner.Get("a").Autovivify(true)
		doc := Value(Hash()).Autovivify(false)
		store(doc, quake)
		if !inner.Get("a").HV().Autovivifies() {
			t.Errorf("%s: the store set what was off already", name)
		}
	}
}

// Quieting what's quiet allocates only the scalar it returns.
func TestQuietedAllocates(t *testing.T) {
	big := Hash()
	for i := range 1000 {
		big.Set(fmt.Sprint(i), i)
	}
	s := Value(big).Autovivify(false)
	if n := testing.AllocsPerRun(100, func() { s.Quieted() }); n > 2 {
		t.Errorf("%v allocations", n)
	}
}

func BenchmarkQuieted(b *testing.B) {
	on := Value(Hash("min", 45000, "max", 55000, "period", "year"))
	off := on.Clone().Autovivify(false)
	b.Run("Quieted", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			on.Quieted()
		}
	})
	b.Run("Quieted, off already", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			off.Quieted()
		}
	})
	b.Run("Clone and Autovivify", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			on.Clone().Autovivify(false)
		}
	})
}
