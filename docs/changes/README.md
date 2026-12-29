# Change records

How each planned change to scalar went: the plan as it was written,
then what happened. The [CHANGELOG](../../CHANGELOG.md) says what
changed for users, and links here; a record keeps the thinking behind
it, for anyone looking back, including whoever plans the next change.

What's still to be done is on the [roadmap](ROADMAP.md), beside these.

The [practice](https://github.com/nukopian/claude-practice/blob/main/PRACTICE.md#change-records)
has the rules for a record: when it's opened, that its questions are settled
before work starts, and that the plan isn't edited after. A record is named for
its id, from the same sequence as the roadmap's, and then the change. Those
opened before 2026-11-09 were named for the day work started, and were renamed
to their ids. They're public, on `main` and in every release, like the rest of
`docs/`, so nothing personal goes in them.

## The template

```markdown
# 2026-0007. Title

**Status:** open | in progress | shipped, unreleased | shipped in v0.5.11 | dropped

**Decisions:** D1 settled: the answer, in a few words. D2 open: the question, in a few words. | None.

**Origin:** roadmap 2026-0007 | a TODO task from grammar's session (grammar <commit>)

**Depends on:** 2026-0003, if anything

**Started:** 2026-10-26, in <commit>

**Finished:** 2026-10-27

## Decisions

- [x] **D1.** The question? The answer, on 2026-10-26, and why.
- [ ] **D2.** A question still open? The options, and the
  recommendation.

## The plan

The plan as it was when work started, word for word: What, Why,
What's known, Steps, Done when.

## What happened

- **Outcome:** against Done when.
- **Changes from the plan,** and why.
- **Measurements,** and how they were taken.
- **Tried and reverted,** with the numbers.
- **What's left,** linked to its roadmap item or `TODO.md` task.
```

## Records

Newest first.

- [Autovivification off, without changing the original](2026-0013-quieted.md),
  roadmap 2026-0013: shipped in v0.6.8.
- [Guide chapters: text, counting, output and speed](2026-0011-guide-chapters-text-counting-output-and-speed.md),
  roadmap 2026-0011: shipped in v0.6.7.
- [Guide chapters: loose data in, typed Go out](2026-0010-guide-chapters-loose-data-in-typed-go-out.md),
  roadmap 2026-0010: shipped in v0.6.7.
- [The reference covers every function, and agrees with the guide](2026-0009-reference-covers-every-function.md),
  roadmap 2026-0009: shipped in v0.6.7.
- [A how-to guide made from tested examples](2026-0008-a-how-to-guide-made-from-tested-examples.md),
  roadmap 2026-0008: shipped in v0.6.7.
- [A hash's or an array's values in one allocation](2026-0007-hash-values-in-one-allocation.md),
  a task from grammar: shipped in v0.6.4.
- [Lazy values](2026-0005-lazy-values.md), roadmap 2026-0005: dropped.
- [A regex engine chosen per pattern](2026-0001-regex-engines.md),
  roadmap 2026-0001: shipped in v0.6.2.
- [Export the path parser](2026-0006-export-the-path-parser.md),
  a TODO task from grammar: shipped in v0.6.1.
- [JSON decimals that keep their digits](2026-0003-exact-decimals.md),
  roadmap 2026-0003: shipped in v0.6.0
- [JSON whole numbers that keep their digits](2026-0002-exact-whole-numbers.md),
  roadmap 2026-0002: dropped.
