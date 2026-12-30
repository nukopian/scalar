# To do

## Keep copies of the paths in At's cache

**From:** grammar's session, 2026-12-30 (grammar 34eb13816c989a1326ed474d8f6d55deb1453b20)
**Waiting on:** nothing

**What:** `At` keeps the steps of each path it reads, in `atCache` (`at.go`), with
the path itself as the key and pieces of it in the steps. A path cut from a long
text shares that text's memory, so keeping it keeps the whole text, for up to
`cacheLimit`, 4,096, paths.

**Why:** 1,000 paths, each cut with `strings.Cut` from a text of 100 KB of its
own, kept 104 MB after a garbage collection (scalar v0.6.8). It needs a program
that takes its paths from larger texts, so it's rare, and it's bounded.
grammar's `Match.At` had the same fault in a cache of its own.

**Steps:**

1. Write a failing test. grammar's `TestKnownPathsKeepNoText`, in
   `match_test.go`, is one: it checks that neither the key nor a step's `Key`
   points into the text.
2. In `compileAt`, after the cache misses, `path = strings.Clone(path)` before
   `parseAt`. A path that's in the cache costs nothing more.
3. Look at the other caches with strings for keys: `pathCache`, `iRegexps`,
   `templateCache`, `regexCache` and `linearCache`. They weren't measured.

**Done when:** the test passes, the others are mended or shown not to need it,
and the CHANGELOG has a line.
