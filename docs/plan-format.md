<!--
SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
SPDX-License-Identifier: Apache-2.0
-->

# The plan

Every run produces a machine-readable plan before it writes anything:
`whatif` stops there, `run` continues. The plan is the backbone, not a
debug flag - the comparison job, the dashboard, the merge request body
and the estate report are all read off it. Two properties are invariant:

- **A plan explains why nothing happens.** Every update that is held
  carries its reason, when the hold lifts and which rule imposed it.
  Absence is never expressed as absence.
- **Nothing downstream of the plan invents a change.** Branches carry
  byte-range edits and tasks; apply consumes those and never a dependency.

The plan is JSON, `--report <path>`; several projects with a `%s` in the
path. `schemaVersion` is 1; the fields below are the ones a reader acts on.

## Top level

| Field | Meaning |
|---|---|
| `pinupVersion`, `generatedAt` | which pinup planned, when |
| `repo.path` | the project |
| `skipped` | only when a `run` skipped the project as a whole: `mergeRequestsDisabled` or `emptyRepository`; the plan then has no dependencies, updates or branches |
| `limits` | `prHourlyLimit`, `prConcurrentLimit` as resolved; the runner enforces them. `rebaseWhen` only when it is `conflicted`, and `noRebaseFailedSecurity: true` only when `rebaseFailedSecurity` is `false` - the values that change what the run does |
| `dashboard` | whether the dashboard issue is kept and its title |
| `branching` | `prefix` (`branchPrefix`) and, during a rename, `prefixOld` (`branchPrefixOld`); the runner counts and prunes under both |
| `deps` | every dependency extracted |
| `updates` | every update planned, held or not |
| `branches` | the branches the updates compose into |
| `warnings` | what could not be done and why, by stage |
| `unmanaged` | with `--coverage` only: pinned versions nothing updates, `{file, line, value}` |
| `stats` | counts and timings; after a `run`, `branchesForeignCommits` counts the branches left alone for somebody else's commits (absent when none); `projectsSkipped` is 1 in the report of a skipped project (absent otherwise) |

## deps

One entry per dependency per file: `manager`, `file`, `depName`,
`packageName`, `currentValue`, `currentDigest`, `lockedVersion`,
`datasource`, `versioning`, `registryUrls`, the `rangeStrategy`,
`minimumReleaseAge` and `pinDigests` the pre-lookup rules gave it, the
`locus` (byte offsets of the value and the digest in the file), and for a
custom manager its `customManager` index and the `captures` the pattern
made. A dependency that is not looked up says why in `skipReason`; one a
rule disabled says which rule in `disabled`. `allowedVersions` is the
constraint a rule set and `allowedVersionsBy` the rule; when the constraint
keeps out every newer release, the skip reason says so - `held by
allowedVersions "/^8\.2\./" (packageRules[12]): 3 newer releases excluded,
the newest 8.5.2` - rather than `up to date`, and the dashboard shows that
line where it leaves an up-to-date dependency bare. A dependency that gets
the update its rule admits while the rule keeps out something newer carries
the same sentence in `heldBack`, and the dashboard shows it after the
update.

A dependency read from an artifact manifest rather than from the file
carries `manager: "artifact"` and an `artifact` object: the manifest's
index, its `source` (a path, a URL, or `artifact <project>@<ref>
<job>:<path>`), and - where the configuration says how the pin is written -
the pin's `after` pattern and `line` template. It is a disabled
dependency until an advisory names a fix
([artifact manifests](artifact-manifests.md)).

### advisoryCoverage

With `osvVulnerabilityAlerts` on, every dependency the run checks says
whether anything would tell it that its current version is vulnerable - the
question Renovate leaves unanswered when it skips a dependency without a
word:

```json
"advisoryCoverage": {"state": "advisories", "sources": ["osv", "packagist"]}
"advisoryCoverage": {"state": "withdrawal", "reason": "no-ecosystem", "withdrawal": "https://apk.example.org/withdrawn.json"}
"advisoryCoverage": {"state": "none", "reason": "other-versioning"}
```

| `state` | Meaning |
|---|---|
| `advisories` | an advisory source was asked about the current version; `sources` names them (`osv`, `packagist`, `private` - the installation's feed, configuration.md#private-advisories; `github-advisories` - a chart vendor's repository advisories, configuration.md#helm-charts-the-vendors-repository-advisories) |
| `withdrawal` | no advisory source has an ecosystem for it, but its publisher's withdrawal list speaks for it: an apk mirror that serves the package publishes `withdrawn.json`, or the installation's image list (`PINUP_WITHDRAWN_IMAGES`) names images on its registry or declares it in `PINUP_WITHDRAWN_IMAGES_SCOPE` |
| `none` | nothing would say so |

A dependency a rule mapped to an OSV package carries the mapping as
`osvPackage` (`{"ecosystem", "name"}`) and the rule in `osvPackageBy`;
one a rule named advisory repositories for carries them as
`advisoryRepositories` and the rule in `advisoryRepositoriesBy`. An advisory
from a GitHub repository carries its page as `url`.
`reason` says why no advisory source was asked: `no-ecosystem` (the
datasource has no advisory ecosystem and the configuration names none),
`other-versioning` (the datasource names one, but this dependency is not
written in its versioning - composer's php platform entries resolved through
an apk datasource), `no-version` (no single version to ask about: a range
without a lock that admits no known release). `withdrawal` names the list in
either covered state. A skipped dependency, and every dependency of a run
with `osvVulnerabilityAlerts` off, carries no `advisoryCoverage`.

The dashboard sums it up under *Detected dependencies* - "covered by a
withdrawal list only: 68 (custom.koh-apk 68); not covered by advisories: 219
(docker 219)" - and so does the advisory watch, as `withdrawalOnly` and
`notCovered` in its report. `notCovered` counts what nothing covers;
`withdrawalOnly` is not part of it.

## updates

One entry per move: `dep` (the dependency as above), `newValue` (the
bytes written), `newVersion`, `newDigest`, `updateType` (`major`,
`minor`, `patch`, `digest`, `pin`, `pinDigest`, `rollback`,
`lockFileMaintenance`, `majorAvailable`), `stream` on a `majorAvailable`
of a series pin (the sibling package of the higher series, `kubectl-1.37`
for a `kubectl-1.36` pin; `newValue` is its newest version, and the
update is held with `rollingMajor`: reported, never written), `declared`
and `effective` risk, the `analyzer` and its `evidence` where one ran
([effective classification](effective-classification.md)),
`releaseTime` with its `timeSource` (the datasource's timestamp or the
cache's first-seen record), `securityFix` with the advisory, and:

- `blocks`: every reason the update is held - `reason`, the `origin`
  (`config`, `packageRules[N]`, or a file the repository carries:
  `file:<path>` with a `pointer`, as a project's `.npmrc`,
  `pnpm-workspace.yaml` or `.yarnrc.yml` for `minimumReleaseAge`), `until` where a hold thaws, `note`.
  Reasons: `minimumReleaseAge`, `schedule`, `dependencyDashboardApproval`,
  `disabled`, `allowedVersions`, `internalChecksFilter`, `hourlyLimit`,
  `concurrentLimit`, `rollingMajor`, `pluginRequired` (a tool missing,
  or a lock pinup cannot refresh governing the manifest - the note names
  it), `taskRefused`, `nothingToRefresh`, `scopeUnchanged` (the
  branch's `postUpgradeTasks` set `dropWhenUnchanged` and changed nothing
  inside their `fileFilters`; the note names the commands and the scope),
  `publishFailed`, `foreignCommits` (the branch carries commits by
  somebody other than the bot; it is left to them, not rebuilt, and the
  note names the authors - a warning, not a failure), `closedByHand`
  (the newest request on the branch was closed by a person without
  merging and carried exactly these edits; a changed update opens again).
  `narrowedRun` concerns a group branch in a run narrowed to one
  package (the fast lane, `--package`) when an open request already
  sits on that branch. Rewritten from the narrowed plan, the branch
  would drop the other members' updates, so the run plans again with
  every dependency the rules may put in that group looked up past the
  cache, as the released package is - a cached answer can predate a
  version the open branch already carries, and the rewrite would step
  that member back - and writes the branch with all of them; every other
  dependency stays skipped. The branch is held with `narrowedRun` only
  when that cannot be trusted - a member's lookup failed or came from
  a stale cache, or the plan failed (the warning says which) - and the
  full scan writes it. A member's update the rules name for another
  branch (its major, say) is held with `narrowedRun` too. A group
  branch with no open request is written from the narrowed plan -
  there is nothing to drop, and the next full run adds the rest.
  `disabled` and `allowedVersions` are the configuration's verdicts
  rather than waits: a full run closes a request whose branch is held
  for one (see `run` in [commands.md](commands.md)).
- `suppressedBy`: the first reason, for readers that need one word.
- `notes`, `compareUrl`: the release notes between the versions and the
  forge's compare page, where the source is known.

## branches

One entry per branch: `name` (Renovate-compatible, so an estate switches
without duplicates; a branch whose request is open under `branchPrefixOld`
keeps that name and says in `plannedName` what it would be called under
the current prefix - a merge request cannot change its source branch, so
the old name lasts as long as the request), `title`, `commitBody` (the
configuration's, rendered), `groupName`, the `updateKeys` it carries,
`edits` (file, byte range, old and new bytes, manager), `tasks` (the
lock refreshes and post-upgrade commands with their scope), `automerge`,
`labels`, `schedule` (the window and when it next opens), `mergeWindow`
(on an automerging branch whose merge waits for a window: `expr`,
`timezone`, `raw` - the expressions as configured - and, as judged when
the plan was made, `active` and `nextOpen`; the run and the arm watch
judge it again at the moment of merging, see
[automerge](configuration.md#automerge)), `existing`
(the merge request already open, if any), and `suppressedBy` with
`heldWith` where the branch as a whole is held - a limit, a task the
allowlist refused, a lock found current, a push that failed.

## artifacts

One entry per artifact manifest the run read (`artifactManifests`): `file`
(the repository file whose build it describes), `manifest` (the index of
the configuration entry), `source`, `format`, and the counts - `components`
the manifest named, `watched` the ones that became dependencies, `declared`
the ones a line of the file already declares, `skipped` by purl type (or
`no-version`, `no-purl`) - with `err` when the manifest could not be read.
Absent from a run without manifests. The dashboard sums the entries up
under *Detected dependencies*.

## warnings

`stage` (`config`, `extract`, `lookup`, `plan`, `analyze`, `apply`,
`publish`, `cache`), `file` where one applies, `msg`. A datasource that could not be
reached, a preset that resolves to nothing, a task whose output left its
scope, a cache too young to judge release ages: warnings, never a failed
run for the rest of the repository.

One of them is about a pin that is not being updated at all: a
`# renovate:` or `# pinup:` annotation that no dependency claims. The
annotation managers allow exactly one whitespace character between the
comment and the pinned line; a blank line or a comment in between does not
hold the update, it removes the dependency from the plan. The run warns per
annotation (`extract`, with file and line) instead of staying silent - the
shape found on three of fifty golden-image Containerfiles on 2026-09-17,
one of them a package with a fixed CVE waiting in the index.

Another is about a pin that IS being updated, and should not have had to
be: a `digest` update whose value did not move and whose tag names a
complete version - `v2.10.0@sha256:…`, not `latest` and not the major line
`2`. A released tag that resolves somewhere new was re-pushed; the content
behind a reference someone pinned by name has been rewritten. As an update
alone it is indistinguishable from `latest` doing exactly what `latest` is
for, and the merge request carries the same title for both.

It is a warning and not a refusal. Re-publishing a tag is sometimes
legitimate (a rebuild against a patched base, a mirror re-copying an
index), and a gate here would block the fix for the very advisory that
caused the rebuild. Where it earns its place is a registry without immutable tag
rules, where nothing else notices at all: the only trace is that the digest
a file pinned is no longer the one the tag answers with, which is what the
planner has just measured on its way to the update.

## unmanaged

Filled only when the run was asked for coverage (`--coverage` on `whatif`
and `run`, or `PINUP_COVERAGE=1`): the checkout is scanned for image
references with a path and upper-case `*_VERSION`/`*_VER`/`*_TAG`
variables, both with a three-part version, that no dependency of the plan
sits on and no annotation claims. Each is `{file, line, value}`. The rules
are those of `advise`'s `coverage/unmanaged-pin` - comments, prose, the
configuration, locks, tests, vendored trees, `ignorePaths` and lines marked
`pinup: coverage-ignore` are left out - see `commands.md`. The dashboard
lists them under "Not updated by anything". An empty or absent list from a
run without the switch says nothing; from a run with it, that nothing was
found.

A narrowed run - the fast lane (`--released`) or `--package` - skips the
scan even with the switch: it looks at one dependency, not the repository.

## Reading a plan

```sh
# every held update with its reason
jq -r '.updates[] | select(.blocks) | "\(.dep.depName) \(.dep.currentValue) -> \(.newValue): \(.blocks[0].reason) (\(.blocks[0].origin.source))"' plan.json

# the branches that would be written now
jq -r '.branches[] | select(.suppressedBy == null) | .name' plan.json
```
