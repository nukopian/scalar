package scalar

// Autovivify sets whether reading through s creates what's missing, and
// returns s; see the reference's Autovivification section. It's on by
// default, as in Perl. Autovivify(false) is the CPAN pragma's
// no autovivification for s and everything it refers to, all the way
// down: Get, At, HV, AV, Exists and Delete create nothing, and a missing
// key, index or level reads as undef, while a write still creates the
// levels it needs. Values stored later take the setting of the array or
// hash they go into.
//
// It changes s, and everything s refers to, for everyone who holds it: for
// data that isn't yours to change, use Quieted.
//
// With one setting, it's for s and everything below it. With two,
// Autovivify(self, deeply), the first is for s itself, an undef s
// dereferenced, and the second for everything below it. Autovivify() is
// Autovivify(true). More than two settings panics. Unlike the pragma, the
// setting belongs to the value, not to a block of code, and All, Values
// and Each create nothing, where the pragma's foreach and each do.
//
// Combined with Lock, a missing key reads as undef rather than panicking,
// and writes still panic. Clone gives a copy with the default setting.
func (s *SV) Autovivify(on ...bool) *SV {
	self, deeply := vivArgs(on)
	var w vivWalk
	w.sv(s, self, deeply)
	return s
}

// Autovivifies reports whether reading through s creates what's missing,
// as Autovivify sets for s itself.
func (s *SV) Autovivifies() bool { return s == nil || !s.noViv }

// AutovivifiesDeeply reports whether reading through what s refers to
// creates what's missing, as Autovivify sets for everything below s.
func (s *SV) AutovivifiesDeeply() bool { return s == nil || !s.noVivDeep }

// Autovivify sets autovivification for a's elements and everything below
// them, as SV.Autovivify does, and returns a. With two settings, the first
// is for a's elements, and the second for everything below them.
func (a *AV) Autovivify(on ...bool) *AV {
	self, deeply := vivArgs(on)
	var w vivWalk
	w.av(a, self, deeply)
	return a
}

// Autovivifies reports whether reading through a's elements creates
// what's missing.
func (a *AV) Autovivifies() bool { return a == nil || !a.noViv }

// AutovivifiesDeeply reports whether reading below a's elements creates
// what's missing.
func (a *AV) AutovivifiesDeeply() bool { return a == nil || !a.noVivDeep }

// Autovivify sets autovivification for h's values and everything below
// them, as SV.Autovivify does, and returns h. With two settings, the first
// is for h's values, and the second for everything below them.
func (h *HV) Autovivify(on ...bool) *HV {
	self, deeply := vivArgs(on)
	var w vivWalk
	w.hv(h, self, deeply)
	return h
}

// Autovivifies reports whether reading through h's values creates what's
// missing.
func (h *HV) Autovivifies() bool { return h == nil || !h.noViv }

// AutovivifiesDeeply reports whether reading below h's values creates
// what's missing.
func (h *HV) AutovivifiesDeeply() bool { return h == nil || !h.noVivDeep }

func vivArgs(on []bool) (self, deeply bool) {
	switch len(on) {
	case 0:
		return true, true
	case 1:
		return on[0], on[0]
	case 2:
		return on[0], on[1]
	}
	panic("scalar: Autovivify takes at most two settings")
}

// vivWalk sets autovivification on everything reachable, each container
// once, as lockSV and the rest lock it, so a structure that refers back to
// itself is set too, and the receiver keeps its own setting. A scalar's
// setting is for itself, dereferenced; an array's or a hash's is for its
// elements, which it gives to those stored later.
//
// It remembers the containers it sets in an array while they fit, and in a
// map after that, so that setting a small structure, such as one of
// grammar's matches, allocates nothing, where a map alone allocates past
// eight containers, and a large one costs no more than a map.
type vivWalk struct {
	n     int
	first [32]any
	rest  map[any]bool // all of them, once there are more than first holds
}

// seen reports whether c has been set already, and remembers it if not.
func (w *vivWalk) seen(c any) bool {
	if w.rest != nil {
		if w.rest[c] {
			return true
		}
		w.rest[c] = true
		return false
	}
	for _, x := range w.first[:w.n] {
		if x == c {
			return true
		}
	}
	if w.n < len(w.first) {
		w.first[w.n] = c
		w.n++
		return false
	}
	w.rest = make(map[any]bool, 2*len(w.first))
	for _, x := range w.first {
		w.rest[x] = true
	}
	w.rest[c] = true
	return false
}

func (w *vivWalk) sv(s *SV, self, deeply bool) {
	if s == nil {
		return
	}
	s.noViv, s.noVivDeep = !self, !deeply
	switch v := s.v.(type) {
	case *AV:
		w.av(v, deeply, deeply)
	case *HV:
		w.hv(v, deeply, deeply)
	}
}

func (w *vivWalk) av(a *AV, elems, deeply bool) {
	if a == nil || w.seen(a) {
		return
	}
	a.noViv, a.noVivDeep = !elems, !deeply
	for _, s := range a.items {
		w.sv(s, elems, deeply) // a hole stays a hole
	}
}

func (w *vivWalk) hv(h *HV, elems, deeply bool) {
	if h == nil || w.seen(h) {
		return
	}
	h.noViv, h.noVivDeep = !elems, !deeply
	for _, s := range h.m {
		w.sv(s, elems, deeply)
	}
}

// adopt gives s, just stored in an array or hash with autovivification
// off, that container's setting, and everything s refers to the setting
// below. A container with the default setting leaves s as it is, so a
// store costs nothing extra unless the setting is in use.
func adopt(s *SV, noViv, noVivDeep bool) {
	if s == nil || !noViv && !noVivDeep {
		return
	}
	s.noViv, s.noVivDeep = noViv, noVivDeep
	s.adoptValue()
}

// adoptValue gives what s refers to s's setting for below it, when that's
// off, as Set does for a value stored in s. An array or hash that has it off
// already is left alone: setting it again would be a write to data that may
// be shared, and a walk at each level of data built from the inside out.
func (s *SV) adoptValue() {
	if !s.noVivDeep {
		return
	}
	switch v := s.v.(type) {
	case *AV:
		if v != nil && !v.quiet() {
			var w vivWalk
			w.av(v, false, false)
		}
	case *HV:
		if v != nil && !v.quiet() {
			var w vivWalk
			w.hv(v, false, false)
		}
	}
}

// quiet reports whether autovivification is off for a's elements and
// everything below them.
func (a *AV) quiet() bool { return a.noViv && a.noVivDeep }

// quiet is AV.quiet for a hash.
func (h *HV) quiet() bool { return h.noViv && h.noVivDeep }

// Quieted returns s's value with autovivification off, all the way down, as
// Autovivify(false) sets it, and leaves s as it was. An array or hash with
// it on is copied, as Clone copies it. One with it off, for its elements and
// everything below, is shared, not copied. So the result can be read by code
// that mustn't change s, and quieting what's quiet already costs next to
// nothing, however big it is.
//
// It only reads s, so several goroutines can quiet one value at once, as
// long as none is changing it. What's shared needs a Lock as well before
// goroutines read it. As in a clone, what's copied is unlocked.
func (s *SV) Quieted() *SV {
	var q quieter
	return q.sv(s)
}

// quieter copies what has autovivification on, and remembers what it has
// copied, so that an array or hash that appears twice, or loops back, is
// copied once. The first few are kept in an array, as vivWalk keeps them,
// so that quieting something small makes no map.
type quieter struct {
	n     int
	first [8]struct{ from, to any }
	rest  map[any]any
}

func (q *quieter) copied(c any) (any, bool) {
	for _, x := range q.first[:q.n] {
		if x.from == c {
			return x.to, true
		}
	}
	to, ok := q.rest[c]
	return to, ok
}

func (q *quieter) remember(c, to any) {
	if q.n < len(q.first) {
		q.first[q.n].from, q.first[q.n].to = c, to
		q.n++
		return
	}
	if q.rest == nil {
		q.rest = map[any]any{}
	}
	q.rest[c] = to
}

func (q *quieter) sv(s *SV) *SV {
	out := &SV{}
	q.fill(out, s)
	return out
}

// fill makes out, a new scalar, s with autovivification off.
func (q *quieter) fill(out, s *SV) {
	out.noViv, out.noVivDeep = true, true
	if s == nil {
		return
	}
	switch v := s.v.(type) {
	case *AV:
		out.v = q.av(v)
	case *HV:
		out.v = q.hv(v)
	default: // a byte string is shared, as Clone shares it
		out.v = v
		s.copyDigits(out)
	}
}

func (q *quieter) av(a *AV) *AV {
	if a == nil || a.quiet() {
		return a
	}
	if to, ok := q.copied(a); ok {
		return to.(*AV)
	}
	out := &AV{items: make([]*SV, len(a.items)), noViv: true, noVivDeep: true}
	q.remember(a, out)
	block := make([]SV, len(a.items)) // in one allocation, as plainCopy's are
	for i, s := range a.items {
		if s != nil { // a hole stays a hole
			q.fill(&block[i], s)
			out.items[i] = &block[i]
		}
	}
	return out
}

func (q *quieter) hv(h *HV) *HV {
	if h == nil || h.quiet() {
		return h
	}
	if to, ok := q.copied(h); ok {
		return to.(*HV)
	}
	out := newHV(len(h.m))
	out.noViv, out.noVivDeep = true, true
	q.remember(h, out)
	block := make([]SV, len(h.m))
	i := 0
	for k, s := range h.m {
		q.fill(&block[i], s)
		out.m[k] = &block[i]
		i++
	}
	return out
}

// attach stores a, which AV made for an undef with autovivification off,
// in that undef, on a's first write, so that reading creates nothing and
// writing creates every level it needs. If the undef has since been given
// another value, a stays on its own, as an array it no longer refers to
// would.
func (a *AV) attach() {
	s := a.owner
	a.owner = nil
	if s.pend() != a {
		return
	}
	s.vivify()
	s.v = a
}

// attach is AV.attach for a hash.
func (h *HV) attach() {
	s := h.owner
	h.owner = nil
	if s.pend() != h {
		return
	}
	s.vivify()
	s.v = h
}
