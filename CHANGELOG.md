# Changes

What changed in each release of scalar, newest first. Each release's
entry is taken from its signed tag message. Versions follow
[semantic versioning](https://semver.org): before v1, a breaking change
bumps the minor version, as v0.4.0 and v0.5.0 did.

Work collects under Unreleased on the `develop` branch, and becomes a
release's entry when `main` is moved to it and tagged
([docs/MAINTAINING.md](docs/MAINTAINING.md) has the steps).

**Moving to a newer version?** Each release from v0.6.8 ends with Upgrading:
what in it can affect a program that uses scalar, and what to do. Read each
one between your version and the new one. Its lines open with one of three
things:

- **Won't compile:** the Go is refused until you change it.
- **Behaves differently:** it still compiles, so nothing tells you. These
  need looking for.
- **Slower:** the same result, for more work.

## Unreleased

Nothing yet.

## v0.6.9 (2026-12-30)

The caches no longer keep the texts that paths and patterns were cut from

- **A path, pattern or template cut from a long text no longer keeps the whole
  text in memory.** `At`, `Find`, `Interpolate`, `M` and the other regex
  functions keep what they've compiled, up to 4,096 of each, and kept the string
  as it came, which shares the memory of the text it was cut from. They keep a
  copy now. A thousand paths, each cut from a text of 100 KB of its own, held
  107 MB, and now hold 0.2 MB.
- Docs: the roadmap is now
  [docs/changes/ROADMAP.md](docs/changes/ROADMAP.md), beside the change records,
  and its items go by priority, in High, Medium and Low lanes, rather than in
  Next and Later. A test, `TestRoadmap`, holds it to the rules.

### Upgrading

Nothing to do.

## v0.6.8 (2026-12-28)

`Quieted`: autovivification off, without changing the original

- **`Quieted` gives a value with autovivification off, and leaves the
  original as it was.** `Autovivify(false)` changes the data it's called
  on, for everyone who holds it, which is a data race when goroutines share
  it. `Quieted` copies what has autovivification on, and shares what has it
  off already, so quieting something quiet costs next to nothing, however
  big it is (roadmap 2026-0013;
  [record](docs/changes/2026-0013-quieted.md)).
- **Storing a value that has autovivification off, in an array or hash that
  does, leaves the value alone.** It was set again, all the way down: a
  write to data that may be shared, and slow for data built from the inside
  out. The one difference you could see is that a part of it you'd turned
  back on stays on.
- `HV.Set` is quicker for a new key in a hash with autovivification off, as
  it is in any other.

### Upgrading

- **Behaves differently:** a value with autovivification off, stored in an array
  or hash that has it off too, keeps any part of it that you turned back on. To
  turn it off all the way down, call `Autovivify(false)` on the value after
  storing it.

## v0.6.7 (2026-11-09)

A how-to guide in chapters, every recipe tested beside its plain Go

- `scripts/readme-pdf.sh` refuses an output that isn't a `.pdf`: a
  document named there by mistake, as in `readme-pdf.sh README.md
  docs/EXAMPLES.md`, would be written over with a PDF.
- Docs: roadmap items and change records are named by an id, the year
  and a serial, such as 2026-0003, rather than a bare number, as in the
  maintainer's other projects. Items 1 to 5 kept their numbers as
  serials, so "roadmap 3" in older commits is 2026-0003, and the
  records were renamed to their ids. Items that must wait for others
  say so with **Depends on:**, and a record's open questions are
  numbered D1, D2 and on.
- Docs: the reference names every exported function and method, and a
  test fails on one it doesn't. Six weren't there: `AV.Items`, the
  elements themselves as a Go slice; `SV.Format`, which makes `fmt`'s
  verbs take Perl's context, in a slice or an exported struct field too,
  but not an unexported one; and the YAML package's `MarshalYAML` and
  `UnmarshalYAML`. The how-to guide and the reference were read side by
  side, and agree (roadmap 2026-0009;
  [record](docs/changes/2026-0009-reference-covers-every-function.md)).
- Docs: every recipe in the how-to guide is generated from a tested
  example, with the same job done in plain Go beside it, which must print
  the same, and links to the examples of the functions it calls, so the
  guide can't drift from the code. The quick start is a recipe too, and
  a test checks every link in the documents resolves
  (roadmap 2026-0008;
  [record](docs/changes/2026-0008-a-how-to-guide-made-from-tested-examples.md)).
- Docs: the how-to guide is in chapters, following a feed from a first
  read to typed Go, with nine new recipes: YAML documents; searching at
  any depth, filtering and routes from data; defaults and chains with
  `Then` and `When`, and reading without changing the data; and numbers
  that arrive as strings, finding what doesn't fit, and a part that stays
  loose in a struct. Each chapter says when scalar is the better choice
  and when plain Go is (roadmap 2026-0010;
  [record](docs/changes/2026-0010-guide-chapters-loose-data-in-typed-go-out.md)).
- Docs: the how-to guide's later chapters gain seven recipes: rewriting
  with captures, repeated words by backreference, and filling in a
  template; grouping by a field, the strongest few, and which stations
  were silent; and writing YAML. "Making it faster" ends with a caution:
  scalars aren't safe to read from several goroutines at once. A new
  chapter, "Growing out of scalar", sets out how to move to plain Go a
  step at a time once the data's shape is known (roadmap 2026-0011;
  [record](docs/changes/2026-0011-guide-chapters-text-counting-output-and-speed.md)).

## v0.6.6 (2026-11-08)

Shared as is: the README says what to expect

- Docs: the README's Status section says `scalar` is made for its
  author's work and shared as is. Bug reports and feature requests are
  welcome as issues, but pull requests aren't accepted; the
  [contributing guide](https://github.com/nukopian/.github/blob/main/CONTRIBUTING.md)
  says why. The package is unchanged.

## v0.6.5 (2026-11-02)

A clearer Rationale, and the record of v0.6.4's speed-up closed

- Docs: the README's Rationale now opens with the author's experience,
  Perl above all, and says how `scalar` holds borrowed shortcuts to the
  standards of any other code. The package is unchanged.
- Docs: the [record](docs/changes/2026-0007-hash-values-in-one-allocation.md)
  of v0.6.4's faster `Hash`, `Array` and `Push` is closed: against the
  released module, grammar parses 13% faster with 32% fewer
  allocations.

## v0.6.4 (2026-11-02)

Building hashes and arrays, faster: found by grammar

- Faster: building hashes and arrays. `Hash`, `Array` and `Push`, given
  the usual list of values that don't flatten, make all their new value
  scalars in one allocation, where they made one or two for each value:
  `Hash` made a spare scalar for every value and then replaced it, and
  `Value` boxed a float or a large integer a second time, everywhere.
  An array of 20 floats builds 2.2 times as fast, with 3 allocations
  rather than 40; a three-key hash a third faster, with 4 rather than 9;
  and grammar parses about 10% faster, with 32% fewer allocations.
  Grammar found it: tuning its own speed, it showed that building
  scalars was most of a parse, where scalar's own benchmarks had never
  built a hash or an array. Now they do. Numbers keep their digits, as
  before. The values are freed together: the reference's
  [What it costs](docs/REFERENCE.md#what-it-costs) says what that means
  for keeping one. ([record](docs/changes/2026-0007-hash-values-in-one-allocation.md))
- Docs: roadmap 2026-0005, lazy values, built by a function on their
  first read, was built and measured for grammar, and dropped: grammar did better by
  naming the captures a code assertion reads, and nothing else needs them.
  Its [change record](docs/changes/2026-0005-lazy-values.md) keeps
  the numbers, and the reference's
  [What it costs](docs/REFERENCE.md#what-it-costs) points to
  `sync.OnceValue` instead.

## v0.6.3 (2026-11-02)

Under the Artistic License 2.0, so pkg.go.dev shows the documentation

- scalar is now under the Artistic License 2.0, as grammar is, rather
  than the same terms as Perl itself. pkg.go.dev hides the documentation
  of a module whose licence includes Artistic-1.0-Perl or GPL-1.0, and
  shows it under Artistic-2.0. Versions up to v0.6.2 keep their terms.
- Docs: [The process](https://github.com/nukopian/claude-practice/blob/main/thoughts/PROCESS.md),
  Iain's essay on how scalar and grammar were made, has moved to
  claude-practice, beside the practice it explains, and the README's
  Rationale links to it. `docs/PROCESS.md` points there.

## v0.6.2 (2026-11-01)

scalar.Linear, Go's regex engine with Backtracking's answers, and S keeps its timeouts

- `scalar.Linear` runs regexes on Go's own engine, beside
  `scalar.Backtracking`, regexp2, which stays the default: nothing
  changes unless a program asks. `MustCompileWith(scalar.Linear, re)`
  chooses it for one pattern, and is an error if `Linear` can't run it;
  `DefaultEngine = scalar.Linear` chooses it for every pattern, and a
  pattern it can't run, such as one with lookbehind, runs on
  `Backtracking` with a warning, once, through `RegexWarn`. `Linear`
  never gives a different answer from `Backtracking`, only a faster one,
  1.2 to 3.4 times as fast in the benchmarks: it translates `\w`, `\d`
  and `\s` to Unicode and numbers groups as regexp2 does, and hands a
  match to `Backtracking` where the text could make the engines differ,
  such as a final newline for `$`. The reference's
  [Choosing an engine](docs/REFERENCE.md#choosing-an-engine-backtracking-and-linear)
  says what it can't run and when it hands over.
  ([record](docs/changes/2026-0001-regex-engines.md); roadmap 2026-0001)
- Fixed: `S` with `g` panics when a match after the first runs past
  `RegexTimeout`, as it does for the first, and leaves the scalar as it
  was. It emptied the scalar silently, and returned a count of 1: a
  record whose later text backtracked badly lost its whole value. regexp2's
  `ReplaceFunc` returns an empty string and no error then, so `S` now
  finds its matches as `M` does. `FuzzLinear` found it.

## v0.6.1 (2026-10-27)

AtSteps, At's path parser for other packages

- `AtSteps` reads a path into its steps exactly as `At` does, with
  `At`'s own parser, for code that checks paths against a known shape,
  such as grammar's `CheckPath`
  ([record](docs/changes/2026-0006-export-the-path-parser.md)).
- The CHANGELOG and change records no longer get PDFs: they're read
  as Markdown, on GitHub or in an editor. `scripts/readme-pdf.sh` builds
  the other documents' PDFs, and refuses these.

## v0.6.0 (2026-10-26)

Numbers that keep their digits, and %, ++ and To nearer Perl

A minor version, as some output changes: see Changed and Fixed below.

- A number read as text keeps its digits when a `float64` can't give
  them back, where it lost them silently before: the id
  `12345678901234567890` and the coordinate `-132.48854465954707381603`,
  read from JSON, YAML or a dump, are written back with every digit.
  Ordinary numbers keep nothing, and cost a count of their digits; a
  whole number beyond `int64` always keeps them, so it prints as an
  integer, as Perl prints one up to 2⁶⁴−1. `To[uint64]` and `Decode`
  read a big whole number exactly, from a kept number or a string of
  digits, which failed before; two ids that differ only in their last
  digits no longer compare equal, and `UniqueNum` keeps both.
  Arithmetic, `Kind` and `Any` still see the float. Reading JSON with
  long numbers costs about 6 to 9% more, and ordinary JSON about 3%.
  The reference's
  [Numbers that keep their digits](docs/REFERENCE.md#numbers-that-keep-their-digits)
  says where this differs from Perl, which reads them as floats.
  ([record](docs/changes/2026-0003-exact-decimals.md); roadmap 2026-0003)
- Changed: `Str` and `MarshalJSON` of such a number, and of a Go `uint64`
  beyond `int64`: `Value(uint64(math.MaxUint64)).Str()` is
  `18446744073709551615`, where it was `1.84467440737096e+19`.
- `To` and `Decode` fill a type that reads text, such as `*big.Rat` or
  `*big.Float`, from a number too, with its exact text: every digit it
  keeps, or the shortest form of its float. They took only strings.
- Fixed: `%` follows Perl for operands beyond `int64`. A whole number up
  to 2⁶⁴−1 is exact and a float below 2⁶⁴ is truncated, so `1e19 % 7` is
  `3`, where it was `0`, as `Int` clamped the float; beyond 2⁶⁴ it's a
  float remainder, as in Perl, and a remainder beyond `int64` keeps its
  digits.
- Fixed: `Inc` increments a string of digits as a string where a number
  wouldn't give the same text, as Perl does: `"007"` gives `"008"`, where
  it gave `8`, and `"12345678901234567890"` gives
  `"12345678901234567891"`, where it gave a float. `"9"` still gives the
  number `10`.
- Reading JSON with decimals is faster, about 10% on a feed of
  earthquakes: a decimal no longer tries to parse as an integer first,
  whose failure allocated an error each time.
- Docs: the reference says where scalar's numbers differ from Perl's, in
  three places it didn't: JSON writes a float in its shortest form, so
  `0.1 + 0.2` is `0.30000000000000004`, where JSON::PP writes `0.3`; a
  negative zero prints as `-0`, where Perl prints `0`; and `2**62` is the
  exact integer, where Perl gives a float.
- Docs: roadmap 2026-0002, keeping whole numbers' digits as a `uint64`,
  as Perl holds a UV, was investigated and dropped for roadmap
  2026-0003, which covers its uses with one mechanism; its
  [change record](docs/changes/2026-0002-exact-whole-numbers.md) keeps
  what it found.
- Docs: each planned change keeps a record in
  [docs/changes/](docs/changes/README.md), opened when work starts: the
  plan as it was written, then what happened, with changes from the
  plan, measurements, and what was tried and reverted. The CHANGELOG
  links to it.

## v0.5.10 (2026-10-26)

Documentation only: the roadmap numbers its items, and keeps ideas

No change in behaviour or in the API: only the roadmap and the
maintainers' guide.

- Docs: the [roadmap](docs/changes/ROADMAP.md) numbers its items, and has a fourth
  group, Ideas, after Later, for what might be done, or never, kept so
  it isn't lost. A number stays with its item as it moves between
  groups and is never used again, so an item can be named by number, in
  pruning and in the CHANGELOG ("(roadmap 7)"). Later now means meant
  to be done, but not yet planned, and the regex engine chosen per
  pattern is idea 1. Wash-ups prune the ideas.

## v0.5.9 (2026-10-26)

Faster substitution with replacement strings, expanded as Perl expands them

No change to the API. Two changes in behaviour, both in replacement
strings and both outside what the reference documented: a reference to a
group that doesn't exist, and `$_`.

- Faster: `S` with a replacement string that refers to the match, such as
  `"$1"`, is about 1.6 times as fast on one line, and 1.8 times with `g`,
  with 40% fewer allocations. It expands each match as it's found, in one
  pass, where regexp2's `Replace` needed a second to count.
- New: replacement strings take Perl's `$+{name}` for a named group, and
  `$+` for the highest-numbered group that took part.
- Changed: in a replacement string, a group that doesn't exist, such as
  `$5` when the pattern has two, gives nothing, as in Perl, rather than
  being left as written; and `$_` is left as written, rather than being
  the whole input. The documented references, `$1`, `${name}`, `$&` and
  `$$`, are unchanged.

## v0.5.8 (2026-10-25)

Documentation only: where Array flattens Go maps, and a roadmap

No change in behaviour or in the API: only the docs and one doc comment.

- Docs: the reference's [Lists flatten](docs/REFERENCE.md#lists-flatten-as-in-perl)
  has a table of what a Go programmer might assume, starting with
  `scalar.Array(m1, m2)`, which is one list of two Go maps' keys and
  values, not an array of two hashes. `Array`'s doc comment says so too.
- Docs: a [roadmap](docs/changes/ROADMAP.md) says what's planned, and why, and the
  README links to it. It starts empty.

## v0.5.7 (2026-10-25)

Autovivify(false), a mode in which reading creates nothing

Adds to the API; nothing that compiled before stops compiling. One
change in behaviour: reading JSON or YAML into a locked scalar returns
an error, where it panicked.

- New: `Autovivify(false)`, on scalars, arrays and hashes, is the CPAN
  pragma's `no autovivification` for a value and everything it refers
  to: `Get`, `At`, `HV()`, `AV()`, `Exists` and `Delete` create nothing,
  and a missing level reads as undef, so data probed for optional fields
  writes out as it was read. A write still creates the levels it needs,
  and values stored later take the setting. `Autovivify(self, deeply)`
  sets a value and what's below it apart; `Autovivifies` and
  `AutovivifiesDeeply` report them. With `Lock` as well, a missing key
  reads as undef instead of panicking. `TestAutovivifyOffMatchesPerl`
  checks nearly 10,000 subscripts against the pragma.
- Changed: `UnmarshalJSON` and `UnmarshalYAML` into a locked scalar, as
  `json.Unmarshal` and `yaml.Unmarshal` call them, return an error with
  Perl's message, `Modification of a read-only value attempted`, instead
  of panicking, and leave the scalar as it was.
- Fixed: `UnmarshalYAML` wrote into a locked scalar, and YAML read into a
  missing element, such as `yaml.Unmarshal(data, h.Get("q"))`, was lost
  rather than stored, as JSON is.
- Docs: `Lock`'s comment said reads that would autovivify panic; that's
  so for a locked hash, but a locked undef reads through as undef.

## v0.5.6 (2026-10-22)

The Dump comparison with Perl needs Data::Dumper 2.188

None of the changes is to the code or the API.

- Docs: the reference said a boolean dumps as `!!1` or `!!0` "as in
  Perl 5.36 and later". It's Data::Dumper 2.188 and later, which comes
  with Perl 5.38; 5.36's Data::Dumper prints `1` and `''`. Dump itself is
  unchanged. `TestDumpMatchesPerl` now skips, saying why, on a Perl
  whose Data::Dumper is older, instead of failing.

## v0.5.5 (2026-10-22)

A weekly vulnerability scan, and a Security section in the README

None of the changes is to the code or the API.

- Security: govulncheck also runs every Monday on `main`, the latest
  release, so a vulnerability published after it is found, not only at
  the next push. GitHub's Dependabot alerts, secret scanning and push
  protection are on. The README has a Security section saying what's
  checked and how often, and how to report a vulnerability.
- The release steps check every check run on the commit before pushing
  `main`, and say what to do about a check stuck "in progress" or a
  `main` refused after its tag went up, both of which happened at
  grammar v0.1.5.

## v0.5.4 (2026-10-22)

The CI badge shows main's status

None of the changes is to the code or the API.

- The README's CI badge names `main`, so it shows the latest release's
  status: without a branch, GitHub's badge said "no status".

## v0.5.3 (2026-10-22)

Planned work goes in TODO.md on develop, and the maintainer's guide is scalar's own

None of the changes is to the code or the API.

- Planned work for a later session is listed in a `TODO.md` on
  `develop`, checked at the start of each session, and gone before a
  release, so it never reaches `main`. CLAUDE.md has the rules, and the
  release steps check for it.
- [docs/MAINTAINING.md](docs/MAINTAINING.md) is scalar's alone, now that
  grammar has its own guide, and `scripts/readme-pdf.sh` builds its PDF.

## v0.5.2 (2026-10-22)

A change log, a maintainer's guide, and the essay on how scalar was made

None of the changes is to the code or the API; this release publishes
the documentation and CI work since v0.5.1.

- Docs: [The process](docs/PROCESS.md), Iain's essay on how scalar and
  grammar were made, linked from the README and CLAUDE.md.
- CI scans the whole history for secrets with gitleaks on every push.
- This change log, a `develop` branch for work (`main` is the latest
  release, and moves only at the next), GitHub releases for every tag,
  and [docs/MAINTAINING.md](docs/MAINTAINING.md), the maintainer's guide.
- The repository is public, from 2026-10-20.

## v0.5.1 (2026-10-19)

HV.Set stores a new key without a placeholder. None of the changes is to
the API.

- HV.Set stores a new key directly, without first making the placeholder
  and closure Get makes for a missing key: two allocations fewer per new
  key. Behind fastPaths, compared with the general code by
  TestSetFastPathSame. Through grammar's benchmarks, a pay parse 2%
  faster, 8 allocations fewer.
- Docs: "What you might assume" says plainly that a missing key or index
  is never a panic for Exists and Delete, only a value of the wrong kind,
  as in Perl; and the reference and phrasebook give Perl's `@{ X }` and
  `%{ X }` as `X.AV()` and `X.HV()`.

## v0.5.0 (2026-10-19)

DeleteOK, the forgiving delete, says whether it removed anything.

- **Breaking:** DeletePath is now DeleteOK, on scalars, hashes and arrays,
  returning the value it removed and Go's comma-ok: ok is true if there
  was something there to remove, even if its value was null. Like GetOK,
  it never creates anything and never panics on the shape of the data.
  `s.DeletePath(k1, k2)` is `v, _ := s.DeleteOK(k1, k2)`.
- Docs: the comments in the read-through example under "What you might
  assume" line up.

## v0.4.0 (2026-10-19)

Get, Exists and Delete take a route of keys. Several of the changes are
breaking.

- Get, Exists and Delete take one key or a route of them, on scalars,
  hashes and arrays: `s.Get("content", 0, "text")` is
  `$s->{content}[0]{text}`. Several keys are always a route, never a
  slice; a slice is Values. A hash's first key is a string and an
  array's an int.
- **Breaking:** Path is gone: use Get with the same keys. PathOK is now
  GetOK.
- **Breaking:** MustPath, CompilePath and PathExpr are gone: At caches its
  parsing, and a benchmark showed compiled paths no longer paid.
  CheckPath(path) checks a path from outside the program.
- **Breaking:** Exists and Delete on a scalar panic where Perl dies, on
  something that isn't the hash or array the key asks for.
- Find on arrays and hashes, as on scalars.
- GetOK, AtOK and Find on a nil hash or array find nothing, as on a nil
  scalar.
- The reference presents nested access by mode, Perl's or looking
  without creating anything, with a table of what you might assume.

The commit adding more keys to AV and HV says its test covers 560 routes;
it covers 2,628.

## v0.3.0 (2026-10-19)

Get, Exists and Delete on a scalar, as Perl subscripts.

## v0.2.0 (2026-10-18)

scalar as a project of its own: its first release as the module
`github.com/nukopian/scalar`, with its history from 2026-10-11, when it
began inside job-meta.

- **Standalone module**, extracted with its history from the project it
  started in. No API changes on the way.
- **Go 1.25 or later.** The floor is set by `golang.org/x/text` v0.41.0,
  the oldest without known vulnerabilities.
- **Documentation**, all on earthquake data: a short README, a how-to
  guide, a reference, an example for every function and method, and a
  Perl → scalar → Go phrasebook whose every row is tested three ways.
- **Tested** against Perl itself, the JSONPath Compliance Test Suite and
  fuzzing, with CI on Linux, macOS and Windows, govulncheck and
  staticcheck.
