# Golden repositories

Each directory is one repository tree (`repo/`), the answers a live run
recorded for it (`lookups.json`: release sets, digests, advisories and
failures by lookup key) and the plan pinup produced from them (`plan.json`),
with `golden.json` naming the moment the plan was made and what the
repository covers. `cmd/pinup`'s `TestGoldenRepositories` re-plans every tree
from the canned answers at that moment and compares byte for byte;
`TestGoldenCoverageIsComplete` asserts that the union of `covers` reaches
every manager, datasource and versioning `wire` knows, or that
`UNCOVERED.json` names the gap with an owner and a reason.

Golden files are read, never rewritten. A new repository is recorded once,
live, with `PINUP_GOLDEN_RECORD=<name> go test ./cmd/pinup -run
TestGoldenRepositories/<name>` and a token in the environment; recording
refuses a directory that already has a plan. A behaviour change is a new
directory reviewed as a diff, or the old plan deleted deliberately in the
commit that explains why.

| Repository | Covers |
|---|---|
| `estate.v3` | the estate's own shapes: a digest-pinned base, annotated apk pins from Wolfi and the estate's index, component includes with a full version and a rolling `@N`, a first-party composer package through the templated gitlab-packages manager, a terraform provider and registry module, a bash tag versioned by its alpine suffix |
| `tfversion.v3` | `terraform-version` and `kustomize` (helm, git-tags declined and failing, docker, github) |
| `gomod.v4` | `gomod` under the runner's own configuration: `go-mod-directive`, `go` and `golang-version`; a pseudo-version pin moving as a digest, an `// indirect` requirement reached only by its security fix, `go mod tidy` beside every module that has a `go.sum` and none for the tree that has not |
| `gitrefs.v3` | `git-refs`: a branch pinned by commit (`expected-commit` under a `# renovate:` line, devops/wolfi-packages' shape) refreshed to the branch head, on the branch Renovate uses; and a `node:24-alpine` job image under the `node` versioning, where the tag is no version and the digest gets pinned - as Renovate pins it (measured on hub node:24-alpine), unlike a range no release satisfies |
| `lock.v5` | composer and npm with lock files: the lock-refresh tasks and a maintenance branch |
| `pyver.v3` | `pypi` under `pep440`: three Python tools pinned in CI variables (the runner's annotation managers for `.gitlab-ci.yml` and component templates), and `engines.node` through `node-version`, a range the current line already satisfies |
| `osv.v2` | the vulnerability fast path: lodash 4.17.20, guzzle 7.4.4, symfony/http-kernel 6.0.0 against OSV |
| `packagist.v2` | Packagist's security advisories beside OSV: typo3/cms-backend 14.3.6 against TYPO3-CORE-SA-2026-022 (CVE-2026-77132), which OSV did not carry when it was recorded on 2026-10-05 - the fix opens from Packagist alone |

## v2 (2026-10-06)

Every directory moved to `<name>.v2` when the plan started to say, per
dependency, whether anything covers it against advisories
(`advisoryCoverage`, plan-format.md). The repositories, the recorded answers
and `golden.json` are byte for byte those of v1; each `plan.json` differs
only by the `advisoryCoverage` objects, and every `plan.md` is unchanged -
`git diff -M` against v1 shows exactly that. The recorded release sets
predate `withdrawalList`, so no golden dependency is in the `withdrawal`
state; that state is covered by the unit tests.

## gomod.v3 (2026-10-06)

The Go toolchain (`golang-version`) is asked as OSV's Go `stdlib` since this
version. `gomod.v3` is `gomod.v2` plus the two OSV answers that asks for -
Go 1.27.0 and 1.27.1, recorded live on 2026-10-06 (no advisories) and
inserted beside the earlier recording, which is unchanged. The plan differs
by the coverage of the three `golang-version` dependencies: the two toolchain
versions are asked, the `go 1.26` language directive is `no-version`.

## lock.v3 (2026-10-06)

pinup merges an update's configuration in Renovate's order since this
version (`resolveUpdate`, after `lib/workers/repository/updates/flatten.ts`):
the package rules, the update type's own object, the rules again - so a rule
wins over `digest`, `lockFileMaintenance` and the rest, where the object used
to win. And a lock refresh shows the rules no dependency: Renovate builds it
from the package file's configuration, so `matchPackageNames: ["*"]` does not
match it, where pinup's placeholder name "lock file" used to. In this tree the
fixture's `*` rule (`schedule: ["at any time"]`) matched the refresh and was
named as the origin of a hold it did not cause; the object's
`after 1am and before 6am` held it all along. `lock.v3` is `lock.v2` with the
repository, the answers and `golden.json` unchanged; the three refreshes are
held as before, until the same moment, and the plan now names `config` as the
origin instead of `packageRules[67]` - `git diff -M` against v2 shows exactly
that.

## estate.v3, tfversion.v3, gomod.v4, gitrefs.v3, lock.v4, pyver.v3 (2026-11-11)

The plan records, on every automerging branch, the window its merge waits
for (`mergeWindow`, plan-format.md): the rules' `automergeSchedule` where a
configuration sets it, else their `schedule`, never on a security fix.
Before, the schedule gated only the creation of a request, and an open one
was merged whatever the hour (devops/gitops-repo!8807, 2026-11-11). The
repositories, the recorded answers, `golden.json` and every `plan.md` are
those of the previous version; each `plan.json` differs only by the added
`mergeWindow` objects - the runner's external throttle
(`* 0,4,8,12,16,20 * * *`) and `lockFileMaintenance`'s
`after 1am and before 6am` - and
`git diff -M` against the previous version shows exactly that. `osv.v2` and
`packagist.v2` are unchanged: none of their automerging branches has a
window.

## lock.v5 (2026-11-12)

An npm bump no longer names its packages on the install command line: it
prunes their entries from the lock (`pruneLock`, a task field) and runs a
bare `npm install --package-lock-only`. Named, npm saved a caret range into
package.json past an exact pin, and with a family that pins itself exactly
(typescript-eslint) still locked it could not move the family at all
(ERESOLVE). The repository, the answers, `golden.json` are those of
`lock.v4`; `plan.json` differs only in the npm refresh - `minimist` moved
from `command` to `pruneLock` - and `plan.md` only in that command, and
`git diff -M` against `lock.v4` shows exactly that.
