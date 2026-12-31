# Maintaining

How scalar is kept: its branches, releases, and the git and GitHub work
done by hand. It's for whoever maintains it, Iain and Claude now. Every
command can be pasted as it stands. The few that need a value say so on
the line before, and set it in a variable on their first line.

[grammar](https://github.com/nukopian/grammar) is kept the same way, and
has [its own guide](https://github.com/nukopian/grammar/blob/main/docs/MAINTAINING.md),
with what's particular to it: the local scalar and the Raku tests.

The repositories sit side by side, with jdc-lab, which uses both:

```
~/Git/github.com/nukopian/scalar
~/Git/github.com/nukopian/grammar
~/Git/github.com/nukopian/jdc-lab
```

## Branches

- `develop` is where work happens. Every commit goes there, and CI runs
  on every push to it.
- `main` is the latest release, and nothing else. It moves only when a
  release is made, by a fast-forward to `develop`, and the release's tag
  is on it. Visitors to GitHub see `main`, so its README and docs describe
  what `go get` installs.
- There are no feature branches, for now: changes are made one at a time.
- [ROADMAP.md](changes/ROADMAP.md) holds what scalar means to do, and
  [docs/changes/](changes/README.md), where it is, a record of each planned
  change: the plan as it was written, and what happened. Both are public, on
  both branches, and in every release. The practice has the rules, for
  [the roadmap](https://github.com/nukopian/claude-practice/blob/main/PRACTICE.md#the-roadmap)
  and for
  [change records](https://github.com/nukopian/claude-practice/blob/main/PRACTICE.md#change-records),
  and they aren't repeated here. `TestRoadmap` checks what a test can.
- `TODO.md`, when there is one, lists work planned for a later session:
  the concrete steps of a roadmap item being worked on, or tasks from
  other repositories' sessions. Its tasks come before the roadmap's
  items. It's committed on `develop` and gone before a release, so it
  never reaches `main`: each task is done, or, if it's a feature rather
  than a step, moved word for word into the roadmap (the practice's
  [Planned work](https://github.com/nukopian/claude-practice/blob/main/PRACTICE.md#planned-work)
  has the rules).

`main` is protected on GitHub. Pushes to it need signed commits, a linear
history (no merge commits) and CI passing on every job, and it can't be
force-pushed or deleted. This holds for admins too. To see the settings:

```
gh api repos/nukopian/scalar/branches/main/protection --jq '{signatures: .required_signatures.enabled, linear: .required_linear_history.enabled, checks: .required_status_checks.contexts, force_push: .allow_force_pushes.enabled, admins: .enforce_admins.enabled}'
```

For a fresh clone, or a checkout still on `main`, switch to `develop`:

```
cd ~/Git/github.com/nukopian/scalar
git fetch origin
git switch develop
git pull --ff-only
```

## Every commit

First bring `develop` up to date and re-read `TODO.md`, if there is one:
sessions in grammar and jdc-lab add tasks to it, mid-session
too, and a commit that completes a task removes it (the practice's
[Planned work](https://github.com/nukopian/claude-practice/blob/main/PRACTICE.md#planned-work)).
Each task opens with **From**
(the session that added it, the date, and the commit that prompted it,
or the last commit and "work uncommitted") and **Waiting on** (what it
needs first, or nothing). A task this session adds to another
repository's `TODO.md` is committed and pushed there at once, after the
same pull, so `TODO.md` only ever changes through commits.

```
git pull --ff-only
if [ -e TODO.md ]; then cat TODO.md; else echo "no TODO.md"; fi
```

Then run these, and check that each one succeeds. Don't pipe `go test`
through `tail` or `grep` to judge it: the pipe's exit status is the last
command's, and hides a failure.

```
gofmt -l .
go vet ./...
go test ./...
```

GitHub sometimes has no macOS runner to give, and CI's macOS job is then
cancelled, with "The job was not acquired by Runner" beside it. That says
nothing about the code. On a Mac, this runs the same checks on a fresh clone
from GitHub, in well under a minute, once the commit is pushed:

```
scripts/macos-check.sh
```

It checks the commit that's checked out, or the one it's given, such as
`v0.6.8`. It says which macOS and which Go it used, as they may be newer than
the runner's: it's good evidence, but not the same machine. A macOS job that
ran and failed still has to be looked into.

Commits are signed, and use conventional prefixes (`feat:`, `fix:`,
`docs:`, `test:`, `ci:`, `refactor:`, `chore:`), saying why as well as what.
To check the signatures of the last ten (`G` is good, `N` is none):

```
git log --format='%h %G? %s' -10
```

Add what changed for users to `CHANGELOG.md` under Unreleased, in the same
commit, and update [ROADMAP.md](changes/ROADMAP.md) if the change ships, starts
or drops a feature.

## Checks for a wash-up

A wash-up comes before every release, and the practice has
[its rules](https://github.com/nukopian/claude-practice/blob/main/PRACTICE.md#how-changes-are-made):
the audit, the record, and the review by a session that didn't write the
fixes. The record takes the next id after the roadmap's `last-id`, from
[the template](https://github.com/nukopian/claude-practice/blob/main/templates/wash-up.md).
These are scalar's checks, whose results go in it. Judge each by its exit
status.

The suite with Perl, in a library that has the modules, and none of it
skipped, which the second command lists; then the race detector and the
linters, at the versions CI uses:

```
cd ~/Git/github.com/nukopian/scalar
perlbrew exec --quiet --with perl-5.42.3@scalar go test ./...
perlbrew exec --quiet --with perl-5.42.3@scalar go test -v -run Perl . | grep -E -- '--- SKIP|Perl not compared'
go test -race -short ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...
```

The last release's own tests, on the new code, in a scratch clone. A test
that fails has found a change in behaviour: it's a fault, or it needs a line
in Upgrading.

```
cd ~/Git/github.com/nukopian/scalar
last=$(git describe --tags --abbrev=0 main)
d=$(mktemp -d)
git clone -q --branch develop . "$d/tests" &&
cd "$d/tests" &&
git rm -q '*_test.go' &&
git checkout -q "$last" -- '*_test.go' docs CHANGELOG.md README.md &&
GOWORK=off perlbrew exec --quiet --with perl-5.42.3@scalar go test ./...
```

The benchmarks, the last release's and `develop`'s in turn, so that a busy
moment falls on both. It takes about two minutes, on a machine doing nothing
else. The same code against itself came out about 1 percent apart, overall, on
2026-12-30, so less than that says nothing. They don't cover everything, so
add one for what changed.

```
cd ~/Git/github.com/nukopian/scalar
last=$(git describe --tags --abbrev=0 main)
d=$(mktemp -d)
git clone -q --branch develop . "$d/new"
git clone -q --branch develop . "$d/old" && git -C "$d/old" checkout -q "$last"
for v in old new; do (cd "$d/$v" && GOWORK=off go test -c -o "$d/$v.test" .); done
for i in 1 2 3 4 5 6; do for v in old new; do "$d/$v.test" -test.run '^$' -test.bench . -test.benchmem -test.benchtime 0.1s >> "$d/$v.txt"; done; done
go run golang.org/x/perf/cmd/benchstat@latest "$d/old.txt" "$d/new.txt"
```

Each fuzz target, for 60 seconds:

```
cd ~/Git/github.com/nukopian/scalar
for f in FuzzReadJSON FuzzNumericPrefix FuzzFind FuzzFaithful FuzzLinear; do go test -run '^$' -fuzz "^$f\$" -fuzztime 60s . || break; done
```

Then the rehearsal, on the programs that use scalar. grammar's git-ignored
`go.work` joins the local scalar, so its suite runs on `develop` as it is:

```
cd ~/Git/github.com/nukopian/grammar
go list -m -f '{{.Dir}}' github.com/nukopian/scalar
go test ./...
```

The first line it prints is the local scalar's folder; if it's in the module
cache, the suite is testing the released one. For jdc-lab, a workspace of its
own, outside both, does the same, and the lab compares its whole output:

```
d=$(mktemp -d)
(cd "$d" && go work init ~/Git/github.com/nukopian/jdc-lab ~/Git/github.com/nukopian/scalar)
cd ~/Git/github.com/nukopian/jdc-lab
GOWORK=off go run ./cmd/pipeline run claude/before &&
GOWORK="$d/go.work" go run ./cmd/pipeline run claude/after &&
GOWORK=off go run ./cmd/pipeline compare claude/before claude/after
GOWORK="$d/go.work" go test ./...
```

Nothing should move, unless Upgrading says it would. Read what was skipped as
well: a comparison that didn't run isn't a pass.

## Making a release

A release is a signed, annotated tag on `main`. Before v1, a breaking
change bumps the minor version (v0.5.1 to v0.6.0) and anything else the
patch (v0.5.1 to v0.5.2). Claude asks before tagging.

1. **Check `develop`:** the wash-up is done and its record finished, with
   [its checks](#checks-for-a-wash-up) and the rehearsal, CI is green on its
   last commit, there's no `TODO.md`, and the history has no secrets.

   ```
   cd ~/Git/github.com/nukopian/scalar
   git switch develop
   git pull --ff-only
   gh run list --branch develop --limit 1
   if [ -e TODO.md ]; then cat TODO.md; else echo "no TODO.md"; fi
   gitleaks git --redact --no-banner .
   ```

   If `TODO.md` is there, its tasks come first: do them, or move a
   feature word for word into ROADMAP.md, or a decision awaiting Iain
   to its item's change record, and delete the file before going on. Check
   ROADMAP.md too: what shipped is out of it, and Now is what's really
   being worked on. Prune the Ideas: keep those with a
   priority, list the rest by id, and Iain
   keeps, promotes or drops each. A promoted idea keeps its id
   and gains Serves and Priority lines; a dropped one is deleted, and the commit message names its id.

2. **Turn Unreleased into the release** in [CHANGELOG.md](../CHANGELOG.md):
   rename the heading to the version and date, as in
   `## v0.5.2 (2026-10-21)`, start the entry with a sentence that sums it
   up (it becomes the tag's title), and above it add a new Unreleased
   holding only `Nothing yet.`, never left blank:

   ```markdown
   ## Unreleased

   Nothing yet.

   ## v0.5.2 (2026-10-21)
   ```

   The first change after the release replaces `Nothing yet.` with its
   entry. `TestChangelogUnreleased` fails if Unreleased is blank, or
   holds both. The entry ends with `### Upgrading`, what a program that
   uses scalar has to do, or `Nothing to do.`, and `TestChangelogUpgrading`
   fails without it. Read each line as someone who has only the line, and
   run what it says on the last release and this one. In each change record whose status is "shipped, unreleased", and its
   line in the records' README, put the version in its place, as in
   "shipped in v0.5.2"; the `grep` lists both, and nothing once they're
   done. Commit (`docs: changes for v0.5.2`), push, and wait for CI.

   ```
   cd ~/Git/github.com/nukopian/scalar
   grep -n 'shipped, unreleased$' docs/changes/*.md
   ```

3. **Write the tag message from the entry,** and read it. The entry is
   also the GitHub release's notes, and the tag message is the same with
   the version in front. Set the version on the first line:

   ```
   v=v0.5.2
   awk -v h="## $v (" 'index($0, h) == 1 {on = 1; next} /^## / {on = 0} on' CHANGELOG.md | sed '/./,$!d' > "$TMPDIR/notes-$v.txt"
   sed "1s/^/$v: /" "$TMPDIR/notes-$v.txt" > "$TMPDIR/tag-$v.txt"
   cat "$TMPDIR/tag-$v.txt"
   ```

4. **Move `main` and tag it.** First check that every check run on the
   commit has completed successfully. `gh run watch` can report a run
   as passed while one of its jobs is still marked in progress, and
   `main`'s protection refuses the push until it isn't. Each check is
   listed once, from `develop`'s push:

   ```
   cd ~/Git/github.com/nukopian/scalar
   gh api "repos/nukopian/scalar/commits/$(git rev-parse develop)/check-runs" --jq '.check_runs[] | "\(.name) \(.status) \(.conclusion)"'
   ```

   Every line ends `completed success`; if one doesn't, see
   [When something goes wrong](#when-something-goes-wrong). Then the
   merge, which is a fast-forward, so `main` gets exactly the commits CI
   tested on `develop`, with their signatures. Set the version on the
   first line:

   ```
   v=v0.5.2
   git switch main &&
   git pull --ff-only &&
   git merge --ff-only develop &&
   git push origin main &&
   git tag -s "$v" --cleanup=whitespace -F "$TMPDIR/tag-$v.txt" &&
   git push origin "$v" &&
   gh release create "$v" --verify-tag --title "$(git tag -l --format='%(contents:subject)' "$v")" --notes-file "$TMPDIR/notes-$v.txt" &&
   git switch develop
   ```

   The `&&`s stop it at the first command that fails, so a refused push makes
   no tag. It leaves you on `main`: `git switch develop` goes back.

   `main` is pushed before the tag is made: pushed together, a tag goes
   up even when `main`'s protection refuses the branch, as grammar v0.5.6's
   first try's did, and has to be deleted before anyone fetches it.

   `--cleanup=whitespace` keeps the message's `### Upgrading`. Without it, git
   takes a line that starts with `#` for a comment and drops it, as it did from
   grammar v0.12.0's tag.

   The release is the page GitHub shows for the tag, and the newest is
   marked Latest in the repository's sidebar. `go get` reads only the
   tag, so a tag without a release still installs, but GitHub would show
   an older version as the latest, as it did until 2026-10-20, when the
   releases from v0.3.0 on were added. `--verify-tag` refuses to make a
   tag of its own if the push didn't happen.

   If the merge says it can't fast-forward, `main` has a commit `develop`
   doesn't. Stop and find out why; don't make a merge commit.

5. **Check that the proxy serves it.** The first fetch makes the Go module
   proxy and checksum database record the tag, for good:

   ```
   v=v0.5.2
   GOPRIVATE= GOPROXY=https://proxy.golang.org go list -m "github.com/nukopian/scalar@$v"
   ```

6. **Bump what uses it.** A scalar release goes into grammar and
   jdc-lab, on their `develop` branches, when they need it, as a task in
   their `TODO.md` or at once. Bump with `GOWORK=off`, so that the check
   is against the published module and not the local checkout that
   `go.work` points at. Set the version on the first line:

   ```
   v=v0.5.2
   cd ~/Git/github.com/nukopian/jdc-lab
   GOWORK=off go get "github.com/nukopian/scalar@$v"
   GOWORK=off go mod tidy
   GOWORK=off go test ./...
   ```

7. **Find the tasks waiting on it.** Look in the other repositories'
   `TODO.md` for tasks whose **Waiting on** this release meets, and tell
   Iain which can now be done. Nothing else tells their sessions it has
   landed. grammar's and jdc-lab's are on `develop`, so the loop reads
   each from its remote branch, whatever the working copy has checked
   out:

   ```
   for r in grammar:develop jdc-lab:develop; do
     repo=${r%%:*}; branch=${r#*:}
     d=~/Git/github.com/nukopian/$repo
     git -C "$d" fetch -q
     if git -C "$d" cat-file -e "origin/$branch:TODO.md" 2>/dev/null; then echo "$repo:"; git -C "$d" show "origin/$branch:TODO.md" | grep -E '^## |^\*\*Waiting on'; else echo "$repo: no TODO.md"; fi
   done
   ```

For grammar's release steps, see
[its guide](https://github.com/nukopian/grammar/blob/main/docs/MAINTAINING.md#making-a-release).

## When something goes wrong

- **A bad commit pushed to `develop`:** fix it in a new commit, or revert
  it with `git revert`, and push. Don't force-push: Iain reviews what's
  pushed, and a rewrite moves it under him.
- **A mistake in a pushed commit message:** leave it, and correct it in
  the next release's change log, as v0.4.0's does.
- **A bad release:** never move or delete a published tag. The proxy and
  checksum database keep it whatever happens to the repository, and
  anyone's `go.sum` records its hash. Release a fixed version instead. To
  steer people off the bad one, add a `retract` directive to `go.mod` in
  the fix (`retract v0.5.2 // why`), so `go get` skips it and `go list -m
  -u` warns about it.
- **A commit made on `main` by mistake,** before it's pushed: move it to
  `develop`, and put `main` back. Do this only if `main` hasn't been pushed
  since:

  ```
  git switch develop
  git cherry-pick main
  git branch -f main origin/main
  ```

- **A push to `main` refused:** the protection did its job. Push to
  `develop` instead, or, at a release, wait for CI to pass on the commit.
- **A check stuck "in progress"** after all its steps passed, as
  grammar's Windows job was on 2026-10-22: GitHub never marked it
  complete. Re-run that job alone. This finds every unfinished check on
  `develop`'s commit and re-runs it:

  ```
  cd ~/Git/github.com/nukopian/scalar
  gh api "repos/nukopian/scalar/commits/$(git rev-parse develop)/check-runs" --jq '.check_runs[] | select(.status != "completed") | .details_url' | sed -E 's|.*/runs/([0-9]+)/job/([0-9]+).*|\1 \2|' | while read run job; do gh run rerun "$run" --job "$job"; done
  ```

  Then check the check runs again, as in step 4.
- **`main` refused after the tag went up:** `git push origin main "$v"`
  sends both, so the tag can be published while `main` is refused. Leave
  the tag as it is: it points at the right commit. Fix the check, then
  push `main` to the tagged commit and make the release. Set the version
  on the first line:

  ```
  v=v0.5.2
  cd ~/Git/github.com/nukopian/scalar
  git switch main
  git merge --ff-only "$v"
  git push origin main
  gh release create "$v" --verify-tag --title "$(git tag -l --format='%(contents:subject)' "$v")" --notes-file "$TMPDIR/notes-$v.txt"
  git switch develop
  ```

## Security checks

These run without anyone starting them, and the README's Security
section tells users about them, so keep the two in step.

- **govulncheck** runs on every push, in `test.yml`, and every Monday on
  `main`, in `vuln.yml`, so that a vulnerability published after a
  release is found. A failed weekly run means a new vulnerability in
  what scalar calls: fix it on `develop` and release, as for any bug.
  GitHub turns off a public repository's scheduled workflows after 60
  days without activity. To check it's still on, and turn it back on:

  ```
  gh workflow list --all -R nukopian/scalar
  gh workflow enable vuln.yml -R nukopian/scalar
  ```

  To run it by hand, on `main`:

  ```
  gh workflow run vuln.yml -R nukopian/scalar
  ```

- **Dependabot alerts** are on, and **Dependabot security updates** are
  off on purpose: they open pull requests against `main`, which moves
  only at a release. An alert is fixed on `develop`, like anything else.
- **Secret scanning and push protection** are on: push protection
  refuses a push with a recognised secret in it, before gitleaks would
  see it.

To see the settings, and any open alerts:

```
gh api repos/nukopian/scalar --jq '.security_and_analysis | to_entries[] | "\(.key) \(.value.status)"'
gh api repos/nukopian/scalar/vulnerability-alerts --silent && echo "Dependabot alerts on"
gh api repos/nukopian/scalar/dependabot/alerts --jq '.[] | select(.state == "open") | "\(.number) \(.security_advisory.summary)"'
gh api repos/nukopian/scalar/secret-scanning/alerts --jq '.[] | select(.state == "open") | "\(.number) \(.secret_type_display_name)"'
```

## Rewriting history

Rarely, history has to change: a file that shouldn't have been committed,
such as the PDFs once were, or a package moving to its own repository.
It's done in a fresh clone, never in the working checkout, with
`git filter-repo` (`brew install git-filter-repo`). filter-repo drops
signatures, so each commit is then signed again with `git commit-tree -S`,
keeping its author, committer and dates, and the commit ids that messages
quote are rewritten to the new ones.

Before pushing, run gitleaks on the rewritten history, and compare the
final tree with the old one (`git diff old-head new-head` shows nothing
but what was meant to change). Push with `--force-with-lease`, naming the
full hash the remote is expected to be at, and the branch spelled out in
full (`refs/heads/main`), so that nothing else can be overwritten. Claude
writes out that command with the real hash, ready to paste. Lift `main`'s
protection for the push, and put it back straight after.

## Moving a package into its own repository

grammar left job-meta this way. In outline:

1. Rename the package inside the repository it leaves first, so the move
   itself is only an extraction, and cut its dependencies on the rest of
   that repository.
2. In a fresh clone, `git filter-repo` keeps only the package's files,
   with their history, and moves them to the new repository's root. Sign
   the commits again, as above.
3. Give the new repository what scalar has: `CLAUDE.md`, `internal/docref`
   (kept identical to scalar's), CI with the gitleaks job,
   `scripts/readme-pdf.sh`, `.gitignore` with `*.pdf`, a LICENSE, and a
   `develop` branch.
4. Tag v0.1.0, then switch the repository it left to import it, and
   delete the old copy.

A private repository's CI can't fetch another private one without a
deploy key. It needs none to fetch a public one.

## Visibility

Before a repository goes public, scan its whole history, since all of it
is published:

```
gitleaks git --redact --no-banner .
```

Then, with Iain's say-so, which is his to give:

```
gh repo edit nukopian/scalar --visibility public --accept-visibility-change-consequences
```

## Tools

`go` (the version `go.mod` asks for, or newer), `gh`, `gitleaks`,
`git-filter-repo`, and for the PDFs, `pandoc` and Prince. grammar's Raku
tests need Rakudo 2025.11, and scalar's Perl tests Perl 5.36 or later,
with List::UtilsBy, YAML::PP and autovivification.
