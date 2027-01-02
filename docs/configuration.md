<!--
SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
SPDX-License-Identifier: Apache-2.0
-->

# Configuration

pinup reads Renovate's configuration language. A repository that has a
`renovate.json` keeps it; the switch from Renovate changes no byte in any
repository.

## Where it comes from

Three layers, resolved in this order:

1. **The run's configuration**, `--config`: a file, or a `local>` preset
   the platform serves (`local>group/runner`, `local>group/runner:release-fast`,
   `local>group/runner:default.yaml`). This is the estate's file: the
   rules, the custom managers, the presets. A name without an extension
   is `.json`; one that spells it (`.yaml`, `.yml`, `.jsonc`, `.json5`)
   is fetched and parsed as written - there is no probing.
2. **The repository's file** in the checkout, exactly one of
   `.pinup.yaml`, `.pinup.yml`, `.pinup.json`, `.pinup.jsonc`,
   `renovate.json`, `renovate.json5`, `.renovaterc`, `.renovaterc.json`.
   **Two of them is an error**, not a silent choice: the one that lost
   would be edited for weeks with no effect — which is also why that list
   is not a precedence. Nothing picks a winner, because there is never a
   contest; it is written YAML first because YAML is the spelling that
   takes comments. Its `extends` may name
   the run's file as `local><runner project>`; pinup answers that name from
   the file it was started with, without a fetch - and it keeps answering
   the project's old name after the file moved, so an estate migrates its
   runner without touching the repositories.
3. **Presets**: Renovate's built-in preset names (`config:recommended`,
   `:disableDependencyDashboard`, …) come from pinup's own preset library,
   written from observed behaviour, not from Renovate's tree. `local>`
   presets of other projects are fetched from the platform.

The repository's file goes over the run's configuration, never instead
of it: the run's file first, the repository's own presets next, its own
keys and rules last, where they decide. A file that extends the runner
already starts with it, and is resolved as written, so the runner's
rules are counted once. A file that does not - a `.pinup.yaml` holding
one dependency back, or one that extends only a narrower preset of the
runner's such as `local>group/runner:typo3-extension` - gets the run's
configuration put under it as its first `extends`, and `print-config
--explain` names that layer `preset:runner>global`. Before 0.69.7 such a
file replaced the run's configuration outright.

The alias a repository extends is always the runner project's
`default.json`, also when the run is started with another of its files
(`release-fast.json`, a partition's file). A repository that extends the
alias therefore runs under the default, not under that file; one without
a file of its own, or with one that does not extend the alias, runs under
the run's file. `whatif` and `run` find that default the same way: from
the platform for a `local>` name, beside the file for a path.

`PINUP_RUNNER_PROJECT` names the runner project when `--config` is a
plain file and the repositories extend it by name.

## How it merges

The semantics are Renovate's, measured against it:

- a key set again by a later layer - a preset listed later, or the file's
  own keys over what it extends - combines the way Renovate combines that
  option (measured over all 224 of its object and array options,
  `tools/capture/merge.sh`):
  - the update-type objects (`major`, `minor`, `patch`, `digest`, `pin`,
    `pinDigest`, `rollback`, `replacement`), `lockFileMaintenance`,
    `vulnerabilityAlerts`, every manager's object (`gomod`, `dockerfile`,
    …), `customDatasources`, `registryAliases`, `constraints`,
    `prBodyDefinitions` and the rest of Renovate's mergeable objects
    **merge key by key**. A repository that sets
    `vulnerabilityAlerts: {groupName: …}` keeps the labels, schedule and
    automerge the runner set there. Inside such an object each key combines
    by the same rule: `addLabels` appends, `labels` and `schedule` replace,
    and a nested object that is not itself one of these options replaces;
  - `packageRules`, `customManagers`, `hostRules`, `ignoreDeps`,
    `addLabels`, `additionalReviewers`, `postUpdateOptions`, `prBodyNotes`,
    the `match*` lists and the other mergeable lists **concatenate**;
  - everything else replaces: `labels`, `schedule`, `ignorePaths`,
    `enabledManagers`, `registryUrls`, and the objects Renovate does not
    merge - `postUpgradeTasks` (a task is read whole, from the layer that
    set it last), `env`, `customEnvVariables`;
  - pinup's own keys (`artifactManifests`, `prConcurrentLimitIgnoreLabels`,
    `rebaseFailedSecurity`) replace, as an option Renovate does not know
    does there;
  - `null` clears a key. An empty list or object does **not**: it adds
    nothing, so the earlier value stands, as in Renovate.

  Until 2026-11-12 only `packageRules`, `customManagers` and `description`
  combined; every other object a later layer set replaced the earlier one
  whole;
- `packageRules` apply in array order;
  for a dependency every matching rule applies, later rules winning per key.
  What a rule sets replaces the value it applies over, with two exceptions
  that merge key by key: `prBodyDefinitions`, and `vulnerabilityAlerts`,
  which combines as Renovate's `mergeChildConfig` combines it - the keys
  the rule sets win one by one, the keys it leaves out stay as the runner
  and the file set them, and inside it `addLabels` appends while `labels`
  and `schedule` replace, as between layers above. A rule with
  `vulnerabilityAlerts: {automerge: false}` therefore keeps the security
  label, the schedule, the absent soak, the `[SECURITY]` suffix and the
  fix's own branch (`groupName: null`); to keep its security fixes in the
  rule's group it names the group inside `vulnerabilityAlerts` too.
  Through 0.79.2 a rule's `vulnerabilityAlerts` replaced the inherited
  object whole: the security fixes of such a rule lost the security label
  and took the routine schedule, soak and group (devops/rpm-packages, the
  php86 extensions), and a rule that needed one key changed repeated the
  runner's whole object;
- rules run twice, as in Renovate: once per dependency before lookup,
  where they can disable it or change its versioning and registries, and
  once per update, where `matchUpdateTypes` (and `matchEffective`) are
  known and a rule can hold it;
- a matcher over a field that is not known does not match: a
  `matchUpdateTypes` rule stays silent before lookup, a `matchEffective`
  rule before an analyzer ran.

Every resolved value keeps its whole origin chain. `pinup print-config
--config … --explain packageRules[25].automerge` prints every source that
set a path, winner last; a held update in the plan names the rule that
held it the same way.

## The keys

What `pinup migrate --config …` reports. Supported means the key does
what it does in Renovate, measured; partial names the difference;
unsupported means nothing reads it and the run says so.

| Key | Status |
|---|---|
| `$schema` | supported |
| `addLabels` | supported |
| `additionalBranchPrefix` | supported |
| `allowedCommands` | supported |
| `allowedVersions` | supported: a range in the scheme's own syntax, else - for every scheme but npm, as in Renovate - an npm range (`>=8.4.0 <8.5.0`) against the version coerced to x.y.z; `/regex/` and `!/regex/`. A dependency whose every newer release it excludes is `held by allowedVersions`, naming the rule and the newest release kept out - not `up to date` |
| `analyze` | supported (pinup's own) |
| `automerge` | supported |
| `automergeDirect` | pinup's own; default on, see [automerge](#automerge) |
| `automergeSchedule` | supported where set; unset, the merge waits for `schedule` instead - see [automerge](#automerge) |
| `branchPrefix` | supported |
| `branchPrefixOld` | supported: a request still open under the old prefix is adopted under its own name, not opened again |
| `branchTopic` | supported |
| `commitMessageAction` | supported |
| `commitMessageExtra` | supported |
| `commitMessageLowerCase` | supported |
| `commitMessagePrefix` | supported |
| `commitMessageSuffix` | supported |
| `commitMessageTopic` | supported |
| `customDatasources` | supported |
| `customManagers` | supported |
| `dependencyDashboard` | supported |
| `dependencyDashboardApproval` | supported |
| `dependencyDashboardTitle` | supported: names the dashboard issue; unset, the issue is "pinup Dashboard" (Renovate's builtin "Dependency Dashboard" does not count as set) |
| `description` | supported |
| `enabled` | supported |
| `enabledManagers` | supported |
| `extends` | supported |
| `extractVersion` | supported, from a custom manager and from a packageRule (the rule's value wins); besides the `version` group, a pattern may name `major`, `minor`, `patch` groups, joined with dots (`^VER-(?<major>\d+)-(?<minor>\d+)-(?<patch>\d+)$` reads `VER-2-15-0` as `2.15.0`) — `version` wins when both are there |
| `fetchChangeLogs` | supported |
| `groupName` | supported |
| `groupSlug` | supported |
| `ignoreDeps` | supported; also for the components of [artifact manifests](artifact-manifests.md#what-a-component-becomes), which are then counted as skipped and neither watched nor asked about advisories |
| `ignorePaths` | supported |
| `ignoreUnstable` | supported |
| `internalChecksFilter` | supported |
| `labels` | supported |
| `lockFileMaintenance` | supported |
| `major`, `minor`, `patch`, `pin`, `digest`, `pinDigest`, `rollback`, `replacement` | supported: the per-update-type objects, overlaid on the resolved rules for an update of that type |
| `matchCurrentValue` | supported |
| `matchDatasources` | supported |
| `matchDepNames` | supported |
| `matchDepTypes` | supported |
| `matchEffective` | supported (pinup's own) |
| `matchFileNames` | supported |
| `matchManagers` | supported |
| `matchPackageNames` | supported |
| `matchUpdateTypes` | supported |
| `minimumReleaseAge` | supported; for npm, a release age the project sets for npm, pnpm or yarn is a floor under it ([below](#a-projects-own-release-age)) |
| `minimumReleaseAgeBehaviour` | supported |
| `osvVulnerabilityAlerts` | supported; composer packages are also checked against Packagist's security advisories (the list `composer audit` reads), which carry a TYPO3-CORE-SA days to weeks before OSV. A Packagist advisory OSV already carries under its CVE or GHSA id is not listed twice; one OSV lacks takes the same path as an OSV finding (`vulnerabilityAlerts`, its labels, no soak, KEV by its CVE). Its fix is the lowest release the advisory's range no longer covers. Packagist that cannot be reached is a warning, never a failed run; `osvTransitiveAlerts` and the advisory watch use it the same way. A dependency that follows a repository's tags (`github-tags`, `github-releases`, `git-tags`) has no package ecosystem; OSV is asked about it in its GIT ecosystem, by repository URL and tag, the tag in use and the nearest newer ones in one batch. A record that lists the tag in use is fixed by the lowest newer tag it does not list - counted only where OSV analysed the record after that tag was seen, since OSV enumerates the affected tags when it analyses a record and a younger tag is absent from it unseen. A record with no such tag is listed without a fix and plans nothing. OSV that cannot be reached is a warning; the update stays the routine one |
| `osvTransitiveAlerts` | pinup's own, off by default: also asks OSV about every package a composer, npm, pnpm or yarn lock pins that no manifest names. A finding makes that lock's refresh a security fix - planned even with `lockFileMaintenance` off, and taking `enabled`, `schedule`, `minimumReleaseAge`, `labels`, `automerge`, `prCreation`, `dependencyDashboardApproval` and `commitMessageSuffix` from `vulnerabilityAlerts` while keeping the maintenance branch. Each finding is also a plan warning, every run while it lasts: a fix outside the constraints of whatever requires the package is out of the refresh's reach. Another lock's refresh on the same maintenance branch that is outside its own window does not hold the security refresh: it stays off the branch until its window (0.63.0; before, a composer.lock outside its window held the package-lock.json security refresh with it). The run also records these packages in the consumer index (marked `lock`, no consumer entry), so the advisory watch asks about them every fifteen minutes and starts the targeted run on a new finding, which plans the lock's security refresh (0.63.0). Nested npm copies (`node_modules/a/node_modules/b`) are not read. A bump of a direct dependency that moves such a package off its advisory is a security fix too (0.70.0): when the new version requires the package (npm `dependencies`, `optionalDependencies`, `peerDependencies`; composer `require`) at a range its locked version falls outside and a fixed version inside, the bump takes `schedule`, `minimumReleaseAge`, `labels`, `automerge`, `prCreation` and `commitMessageSuffix` from `vulnerabilityAlerts` and stays on its own branch, its group included - not `enabled` or `dependencyDashboardApproval`, a rule's decision about the dependency stands, and a major is not merged on its own unless `vulnerabilityAlerts.automergeMajor` says so. Its branch is titled and labelled by the fix whichever member comes first, a sibling outside its window stays off it until then, as for every security fix. The requirements are read from the registry only for a bump whose lock has a finding, and cached. The refresh reads the lock back: if the package did not move, the `[security]` title goes and the request and the dashboard say so. Before, the fix travelled as a routine group member (development/moselwal/collab-rte, 2026-11-12: vitest 4.1.12, the only way out for `@vitest/mocker` 4.1.11, waited for the npm group's four-hourly window untitled). Go modules need none of this: an indirect requirement is in `go.mod` and gets its own security update |
| `packageRules` | supported |
| `pinDigests` | supported |
| `platformAutomerge` | supported |
| `postUpgradeTasks` | supported |
| `prBodyDefinitions` | supported |
| `prBodyNotes` | supported |
| `prConcurrentLimit` | supported; a branch that fixes an advisory (`vulnerabilityAlerts`) is not held by it, and requests labelled with `prConcurrentLimitIgnoreLabels` are not counted |
| `prConcurrentLimitIgnoreLabels` | pinup's own: labels whose open requests hold no slot of `prConcurrentLimit` - requests that wait for a person by design, such as a cluster minor behind a runbook |
| `prHourlyLimit` | supported; a branch that fixes an advisory is not held by it |
| `rangeStrategy` | supported |
| `overrideDatasource` | supported in packageRules: the dependency is looked up at that datasource, without the manager's registry URLs |
| `overridePackageName` | partial: a literal name; Renovate's templates are not expanded |
| `registryUrls` | supported |
| `schedule` | supported: it gates the creation of a request, and an open one is kept current outside it (`updateNotScheduled`); unlike Renovate it also gates the merge, unless `automergeSchedule` is set - see [automerge](#automerge) |
| `semanticCommitScope` | supported |
| `semanticCommitType` | supported |
| `semanticCommits` | supported |
| `separateMajorMinor` | supported |
| `timezone` | supported |
| `trustEffective` | supported (pinup's own) |
| `versioning` | supported |
| `vulnerabilityAlerts` | supported; a fix for a CVE CISA lists as exploited goes first and waits for no release age or approval - see [Known exploited vulnerabilities](#known-exploited-vulnerabilities). A branch that carries a security fix is not held by another member's `schedule`: when the fix shares a branch with an update outside its window (a `groupName` both match, or `vulnerabilityAlerts.groupName`), the branch opens with the fix and the other member stays off it until its own window, as a member still inside its `minimumReleaseAge` stays off an actionable group, and then joins the request if it is still open. Nor does such a branch merge inside another member's merge window. A fix that is a major update is opened but not armed, whatever `vulnerabilityAlerts.automerge` says, unless `vulnerabilityAlerts.automergeMajor` is `true` (see [Known exploited vulnerabilities](#known-exploited-vulnerabilities)). A member awaiting `dependencyDashboardApproval` still holds the branch (2026-11-12; before, the Go security fix on `devops/images/golang`'s snapshots group waited for the Tumbleweed pin's four-hourly window) |
| `commitBody` | supported: rendered per branch with the update's variables (`updateType`, `depName`, …) |
| `executionTimeout` | partial: the runner's `PINUP_EXECUTION_TIMEOUT` decides, never a repository |
| `matchCurrentVersion` | partial: matched as a version, not as a range |
| `matchJsonata` | partial: `isLockfileUpdate` and `sourceUrl` only, what the reference estate uses |
| `matchSourceUrls` | partial: the URL as the datasource reported it |
| `postUpdateOptions` | partial: `gomodTidy` is what the gomod lock refresh does anyway; the others are unread |
| `prCreation` | partial: `immediate` only; the not-pending deadlock is gone by design |
| `rebaseWhen` | partial: a branch with foreign commits is left alone - held with `foreignCommits`, a warning and not a failure. Otherwise a branch is rebuilt on the current base when the base moved, except while its pipeline is still queued or running and it merges cleanly - and, with `conflicted`, whenever it merges cleanly, its pipeline finished or not. Either way a changed edit, a conflict or the dashboard's rebase box pushes. `never` is not honoured. After every push automerge is armed again, since GitLab cancels it on a push. A security request whose pipeline failed is rebuilt once the base moved past it, whatever `rebaseWhen` says (`rebaseFailedSecurity`) |
| `separateMinorPatch` | partial: read into the template variables; `separateMajorMinor` decides |
| `separateMultipleMajor` | partial: read into the template variables; `separateMajorMinor` decides |
| `separateMultipleMinor` | partial: read into the template variables; `separateMajorMinor` decides |
| `matchCategories` | unsupported: no category model; the rule never fires and `migrate` says so |

A key not in this table is not read; `migrate` lists it as unsupported.

## pinup's own keys

| Key | Where | Meaning |
|---|---|---|
| `analyze` | a rule | ask an analyzer what actually changed for this dependency's updates; off by default, since it fetches both versions ([effective classification](effective-classification.md)) |
| `matchEffective` | a rule | match the analyzer's label: `patch`, `minor`, `major`, `breaking-values`; never fires while the label is unknown |
| `trustEffective` | a rule | let an automerge a `matchEffective` rule switched on stand although the declared label is stricter; without it the stricter label wins |
| `automergeMajor` | `vulnerabilityAlerts` | `true`: a security fix that is a major update keeps `vulnerabilityAlerts.automerge` instead of being opened unarmed; off by default ([known exploited vulnerabilities](#known-exploited-vulnerabilities)) |
| `automergeMajorDelay` | `vulnerabilityAlerts` | `"2 hours"` (`minimumReleaseAge`'s form): under `automergeMajor`, a major security fix opens at once but merges no sooner than this long after its merge request opened; minor, patch and every other update are unaffected. Unset, `null` or `"0"`: no wait. A value that is not an age arms nothing ([a wait before a major security fix merges](#a-wait-before-a-major-security-fix-merges)) |
| `osvEcosystem` | `customDatasources.<name>` | the [OSV ecosystem](https://ossf.github.io/osv-schema/#appendix-ecosystems) this custom datasource's packages belong to, e.g. `"Wolfi"`; with it, `osvVulnerabilityAlerts` asks OSV about them ([advisory coverage](#advisory-coverage)) |
| `osvPackage` | a rule | `{"ecosystem": "Go", "name": "github.com/aquasecurity/trivy"}`: ask OSV about the matched dependencies as this package, for a pin whose datasource has no advisory ecosystem ([advisory coverage](#mapping-a-pin-to-an-osv-package)) |
| `advisoryRepository` | a rule | `"grafana-community/helm-charts"` (or a list): the GitHub repositories whose own security advisories name the matched Helm charts; replaces the repositories the chart's index names ([Helm charts](#helm-charts-the-vendors-repository-advisories)) |
| `releaseNotesAdvisories` | top level | `true`: for a dependency that follows a GitHub repository's tags, read the CVE ids the newer releases' notes name and take each the [CVE List](https://www.cve.org) confirms - published, naming the repository's name as a word in a description, title or affected product, and published after the version in use was released - as an advisory fixed by the lowest release whose note names it. The note alone never counts: whoever controls a release writes its notes, and the release age exists to hold such a release. An id a note at or below the version in use names already is not taken. Off by default; a note or a record that cannot be read is a warning and no fast path (closes the gap OSV leaves for a C project such as ClamAV: on 2026-11-19 OSV had no record for 1.5.5's ten CVEs a day after the release, the CVE List had them within half an hour) |
| `dropWhenUnchanged` | `postUpgradeTasks` | `true`: a branch whose tasks changed nothing inside their `fileFilters`, while files inside them exist, is not written; a pin bump that moves no lock opens nothing ([tasks](tasks-and-plugins.md#dropping-a-bump-its-tasks-left-unchanged)) |
| `rebaseFailedSecurity` | top level | `true` (the default): a security request (`vulnerabilityAlerts`, one that fixes an advisory) that the run would keep as it is - `rebaseWhen: conflicted`, or a pipeline still running - is rebuilt on the default branch when its head pipeline **failed** and the default branch has moved past the base its diff was taken against (GitLab's `diff_refs.base_sha`, an ancestor of the default branch's head). A retried pipeline builds the old commit again, so a security request whose branch predated a fix on the default branch stayed red (devops/rpm-packages, four security requests for two days, 2027-01-01). At most once per default-branch commit: the commit it was rebuilt onto is recorded in the request's description (`<!-- pinup:rebased-onto <sha> -->`), and a request that fails again on it waits for the next commit there - no loop when the failure is not one the default branch fixes. Only a request that is the bot's alone, as the [arm watch](commands.md#arm-watch) judges it: opened by the token's own account, from a branch under the bot's prefix, every commit signed by one of its keys as the platform verified it. A pipeline that is running, canceled, skipped or green, or that ran for an older head, rebuilds nothing. `false` turns it off; the plan then carries `limits.noRebaseFailedSecurity`. GitLab only; costs one call per kept security request, plus - only for a failed one behind the default branch - the bot's identity once per run and one call per commit |
| `artifactManifests` | top level | the manifests of what the build shipped - an SBOM, a Trivy report, a module list - whose components are watched for advisories and, where `pin` says how, raised past a fix ([artifact manifests](artifact-manifests.md)) |

### pinup's own keys and Renovate

Renovate refuses a configuration that carries a key it does not know - not
the key, the whole file. Measured with `renovate-config-validator` 43.204.0
(2026-10-06): every key in the table above, and `osvTransitiveAlerts`,
`automergeDirect` and `prConcurrentLimitIgnoreLabels`, is an *"Invalid
configuration option"*; `osvEcosystem` inside a custom datasource is *"key
is not allowed"*, and so, by the same rule, are `dropWhenUnchanged` inside
`postUpgradeTasks` and `automergeMajor` (and `automergeMajorDelay`) inside `vulnerabilityAlerts`.

So a pinup-only key belongs in a file Renovate never reads:

- the repository's **`.pinup.*`** file (`pinup migrate --to yaml` writes one), or
- the **run's own configuration** (`--config`), the estate's shared preset that
  only pinup runs against.

A `renovate.json` keeps Renovate's keys only. That is what keeps a shadow run
working - Renovate and pinup side by side against the same repository while
an estate moves - and what lets a repository go back. `pinup advise` names
each pinup-only key such a file carries (`compat/renovate-rejects`), with its
pointer. An estate that runs pinup alone may keep pinup's keys in its shared
preset; Renovate never reads it there.

## Automerge

`automerge: true` asks the platform to merge the request once its checks
pass. On GitLab that is one call to the merge endpoint with
`merge_when_pipeline_succeeds`, and pinup makes it on the run after the one
that opened the request — the request needs a pipeline before GitLab will
arm anything.

**`automergeDirect`** (default `true`) decides what happens when that call is
accepted and arms nothing. GitLab 19.4-ee does exactly that: it answers 2xx,
`merge_when_pipeline_succeeds` stays `false`, and the request sits there.
Measured on `devops/gitops-repo!2808` (2026-09-22) — reported as automerging,
open for 125 minutes with a green pipeline, and finally merged outright by a
later run. With `automergeDirect`, pinup instead merges it there and then,
but only where GitLab itself reports `detailed_merge_status: mergeable`: with
the pipeline already finished, arming would have had nothing left to wait
for.

Turn it off — `"automergeDirect": false`, globally or in a `packageRules`
entry — to keep the older behaviour: the request stays open for a later run,
and the run reports that it was not armed rather than claiming an automerge
that did not happen. Turning it off never turns automerge *on*; it only
changes how one that is already allowed is carried out.

`automerge: false` remains the way to stop pinup merging at all.

**A revert is not merged again on its own.** A request whose edits - the
file rows of its description and the dependencies it names - are exactly
those of a request merged before on the same branch is opened without
automerge, with a note saying which request merged them; the base no longer
carrying them means someone took them back. The note stays in the request
and every later run withholds again while the edits are the same; a changed
update arms as usual (0.71.0; before, the run after the one that opened the
request armed it). A branch with no file row - a lock file refresh, which
names its command rather than the bytes it writes - has no such fingerprint
and is never withheld or held as closed by hand for an earlier refresh
(0.71.0; before, every lock file refresh read as the one merged before it).

**On the dashboard**, an open request GitLab has armed is listed as *merges
automatically when green*. pinup's own merge starts no run, so the dashboard
is written again only by the next full scan or push run, up to four hours
later; a request so marked may be merged already.

### When the merge happens: the merge window

A request is merged only inside its **merge window**: the
`automergeSchedule` of the update's rules where a configuration sets it,
otherwise their `schedule`, in the configuration's `timezone`. The
`schedule` alone gates the creation of a request; a request that exists is
rebased and kept current outside it, as in Renovate (`updateNotScheduled`),
but not merged. Renovate gates the merge on `automergeSchedule` alone, whose
default is `at any time`; pinup falls back to `schedule` while
`automergeSchedule` is unset, so a rule that keeps an update into a window
with `schedule` keeps its merge there too. An explicit
`"automergeSchedule": ["at any time"]` opens the merge around the clock for
a rule whose `schedule` only paces creation. A security fix merges at any
time, and so does a branch that carries one, whatever window its other
members bring.

The window is judged at the moment of merging, by every path that merges,
and a request outside it is left open with a line saying so, on the run's
line for the request and as `deferred` in the arm watch's output:

```text
automerge deferred: outside the merge window "* 3-5 * * *" (Europe/Berlin); next opens 2026-11-12 03:00 CET
```

Merge-when-pipeline-succeeds cannot be bounded by a window - armed at 05:50
for a pipeline that finishes at 06:10, GitLab merges at 06:10. On GitLab a
request with a merge window is therefore never armed: the
[arm watch](commands.md#arm-watch) merges it outright, every ten minutes,
once its head pipeline has succeeded and GitLab calls it mergeable inside
the window, whatever `automergeDirect` says, and it takes back an arm the
bot finds on such a request (one a person set stays). The cost is up to ten
minutes between a green pipeline and the merge, and a pipeline that turns
green in the window's last minutes waits for the next window. Without the
arm watch - on GitHub - the run arms the request inside the window and takes
the arm back on its first pass outside it.

Through 0.65.4 the window gated the creation alone: devops/gitops-repo!8807, a
database image under a night window, was rebased outside the window by the
four-hourly run and merged by the arm watch at 09:13, and every tenant's
database restarted in the daytime (2026-11-11).

## Known exploited vulnerabilities

With `osvVulnerabilityAlerts` on, every advisory OSV reports is also checked
against CISA's [Known Exploited Vulnerabilities](https://www.cisa.gov/known-exploited-vulnerabilities-catalog)
catalog by its CVE id and aliases. The catalog is read only when a run has an
advisory to check, and kept in the cache for a day; when CISA cannot be
reached a cached copy older than that is used, with a warning.

A security fix for a CVE in the catalog:

- is the first branch of the plan, so the run creates its merge request before
  any routine update;
- is held by no `minimumReleaseAge` and no `dependencyDashboardApproval`,
  whatever `vulnerabilityAlerts` or the rules say - like every security fix it
  already ignores `prConcurrentLimit` and `prHourlyLimit`;
- carries the label `security:kev` beside the configured ones;
- is listed in the dashboard's *Known exploited vulnerabilities* section with
  CISA's dates and where its merge request stands, and named at the top of the
  merge request.

A fix that is only available as a major update is opened at once like any
other, and says so in both places. It is not merged on its own: a security
fix that is a major update - exploited or not - has `vulnerabilityAlerts.automerge`
overridden to off, and its merge request's evidence says so (decided
2026-10-04). **`vulnerabilityAlerts.automergeMajor: true`** (pinup's own, off
by default) lets it keep `vulnerabilityAlerts.automerge` instead, so a green
major fix merges like a minor one; the evidence then names that key. It arms
nothing where `vulnerabilityAlerts.automerge` is off. For an exploited CVE
this means a major merged with no soak and no approval, on its pipeline
alone - set it where the pipelines are what you trust a major to. Added in
2026-12 after a green major fix (`go.opentelemetry.io/otel/sdk/log` v0.22.0 to
v1.47.0) waited 27 days for a person. A dependency whose exploited CVE has no
fix release is listed in the same section with the reason.

### A wait before a major security fix merges

**`vulnerabilityAlerts.automergeMajorDelay`** (pinup's own, unset by
default) makes a major security fix that `automergeMajor` arms wait before
it merges: `"2 hours"` opens the merge request at once, as before, and
merges it on a green pipeline no sooner than two hours after the request
was created - KEV included. A minor, patch, digest or lock refresh fix, and
every routine update, is not affected. The wait is measured from the
request's creation on the platform, not from the release: an advisory often
names a fix released weeks earlier, so a release age would rarely hold
anything; the point is that a person sees the request open before it lands.

The request is not armed until then - merge-when-pipeline-succeeds would
merge it on its first green pipeline - and the run's line and the
[arm watch](commands.md#arm-watch) say `automerge deferred: waits 2h0m0s
after the merge request opened; merges from <time>`. The hidden marker
carries the wait (`<!-- pinup:automerge direct delay=2h0m0s -->`), so the
arm watch judges it without the configuration and arms the request on its
first pass after the wait, at most ten minutes later. A delay that is not an
age keeps the fix unarmed, and its evidence says why. Decided 2026-12-20:
majors wait two hours, everything else merges as before.

Two things the catalog does not override: a project's own release age (the
next section), because the package manager would refuse the fix, and the
schedule, which `vulnerabilityAlerts.schedule` decides.

## Advisory coverage

The sources, how their answers merge and why there is more than one:
[advisory sources](advisory-sources.md).

`osvVulnerabilityAlerts` asks OSV about the dependencies whose datasource has
an OSV ecosystem: npm, packagist, go, pypi, maven, crate, rubygems and nuget -
and the Go toolchain, `golang-version`, as OSV's Go package `stdlib` (Go
1.22.0 has 68 advisories there). Only a toolchain release `x.y.z` is asked; a
`go 1.26` language directive in a go.mod names no toolchain and is
`no-version`.
A custom datasource has none of its own - a URL template says nothing about
what it serves - unless its definition names one:

```json
"customDatasources": {
  "wolfi": { "defaultRegistryUrlTemplate": "…", "osvEcosystem": "Wolfi" }
}
```

A named ecosystem is asked only for dependencies written in its versioning:
`Wolfi` for `versioning=apk` pins. A custom datasource that also resolves
other values - composer's php platform entries resolved through the same
datasource are semver - leaves those unasked. Findings behave like any
other OSV finding: the `vulnerabilityAlerts` branch, no release age, CISA's
catalog. The advisory watch asks the same, from the ecosystem the run wrote
into the consumer index.

Every dependency the run checks lands in one of three states, written on it
in the plan ([`advisoryCoverage`](plan-format.md#advisorycoverage)): an
advisory source was asked; only its publisher's withdrawal list speaks for
it (an apk mirror's `withdrawn.json`, the installation's
`PINUP_WITHDRAWN_IMAGES` list); or nothing does, with the reason. The
dashboard states both gaps under *Detected dependencies*, and the watch in
its output - "covered by a withdrawal list only: 12 (custom.koh-apk 12); not
covered by advisories: 30 (docker 30)" - so that no advisory is never read
as checked.

An older pinup ignores `osvEcosystem`: `customDatasources` reads only the
keys it knows, so a configuration can carry it before the runner does.

### Mapping a pin to an OSV package

A binary released on GitHub, a terraform provider, a tool pinned by tag:
their datasource has no advisory ecosystem, yet the software is often a
package OSV knows. A rule says so, explicitly:

```json
"packageRules": [{
  "matchDepNames": ["aquasecurity/trivy"],
  "osvPackage": {"ecosystem": "Go", "name": "github.com/aquasecurity/trivy"}
}]
```

The matched dependencies are asked in that ecosystem under that name - trivy
0.50.0 has 8 advisories there (checked 2026-10-06) - and take OSV's path like
any other finding; the plan names the rule (`osvPackageBy`). pinup never
guesses a mapping from a repository name: a pin no rule maps stays
`no-ecosystem`. An explicit mapping is asked in its ecosystem even where the
datasource has one of its own. `osvPackage` is pinup's own key: it belongs in
a `.pinup.*` file or the run's own configuration
([pinup's own keys and Renovate](#pinups-own-keys-and-renovate)).

### Helm charts: the vendor's repository advisories

Neither OSV nor GitHub's global advisory database has a Helm ecosystem, so
no database answers for a chart. Chart vendors publish their advisories on
their own GitHub repository instead (*Security → Advisories*), and those
name the chart in a machine-readable form: GHSA-jmcf-mrh6-hp33, published by
`grafana-community/helm-charts` on 2026-12-10 and absent from
`/advisories`, names `grafana-community.github.io/helm-charts/loki` and
`ghcr.io/grafana-community/helm-charts/loki`, `< 22.0.0`, patched in
`22.0.0`. With `osvVulnerabilityAlerts` on, pinup reads them (0.74.0):

- **Which repositories.** The ones a rule names, first:

  ```json
  "packageRules": [{
    "matchDatasources": ["helm"],
    "matchPackageNames": ["falco"],
    "advisoryRepository": "falcosecurity/charts"
  }]
  ```

  Without one, a `helm` dependency is asked at every github.com repository
  its index names in the newest entry's `sources` and `home`
  (`https://github.com/argoproj/argo-helm` and
  `https://github.com/argoproj/argo-cd` for argo-cd; a path below the
  repository, `…/tree/main/charts/x`, counts as the repository). A chart
  whose index names only its application's repository, or none, needs the
  rule: the advisories live where the chart lives. pinup never guesses a
  repository from a name. The rule also reaches a chart pinned as an OCI
  reference through `datasource=docker`, which has no index to read.
- **Which advisories.** A published advisory counts when one of its packages
  is the dependency under the same name - the chart's repository URL and
  chart for `helm` (`https://grafana-community.github.io/helm-charts` +
  `loki`, or `oci://ghcr.io/grafana-community/helm-charts` + `loki`), the
  package name for any other datasource - compared without scheme
  (`https://`, `oci://`), trailing slash or case, and its
  `vulnerable_version_range` (`< 22.0.0`, `>= 1.0.0, < 1.2.3`) covers the
  version in use. A mirror of the chart under another URL is not matched:
  its consumers follow the mirror, whose own catalog entry gets the fix.
- **What it does.** The same as any advisory: the fix is the lowest release
  at or above `patched_versions` (or, without one, the lowest release the
  range no longer covers), planned under `vulnerabilityAlerts` with the
  `[security]` title, its labels, no release age, no schedule, CISA's
  catalog by the advisory's CVE, `vulnerabilityAlerts.automergeMajor` for a
  major fix. The merge request, the dashboard line and the plan report link
  the advisory with its severity; the plan records it in `advisories` with
  its `url`, the coverage as `github-advisories`. An advisory without a fix
  release is a finding on the dashboard, without a branch.
- **Failures.** A repository is read once per run, anonymously or with
  `GITHUB_COM_TOKEN` (anonymous reads are sixty an hour). One that cannot
  be read - missing, unreadable, rate-limited - is a warning on the plan and
  the dashboard, and the chart is planned without its advisories; after a
  rate limit, the rest of the run asks no further repository.

`advisoryRepository` is pinup's own key: it belongs in a `.pinup.*` file or
the run's own configuration
([pinup's own keys and Renovate](#pinups-own-keys-and-renovate)).

### Private advisories

No public advisory database carries an installation's own artefacts - a
composer package on its GitLab registry, a CI component, a project tagged
on its instance. `PINUP_PRIVATE_ADVISORIES` names a feed of their
advisories in the [OSV schema](https://ossf.github.io/osv-schema/), and pinup
answers it like OSV: a finding takes the `vulnerabilityAlerts` path, its
labels, no release age, CISA's catalog through the record's CVE alias; an
advisory OSV or Packagist already carries under one of its ids is not
listed twice. With a feed, gitlab-packages, gitlab-tags and gitlab-releases
dependencies are asked and count as covered (`sources: ["private"]`).

It is an installation setting, not a configuration key: the runs and the
advisory watch - which reads no configuration - ask the same feed, and no
repository's file carries a key Renovate would refuse. A feed on the
instance's package registry is read with the platform token.

A record names its package by purl, the form a CSAF product tree carries,
or by OSV ecosystem and name; a dependency is asked as:

| Datasource | purl | Ecosystem, name |
|---|---|---|
| `packagist`, `gitlab-packages` | `pkg:composer/<vendor>/<name>` | `Packagist`, `<vendor>/<name>` |
| `gitlab-tags`, `gitlab-releases` | `pkg:gitlab/<group>/<project>` | `GitLab`, `<group>/<project>` |
| `npm` | `pkg:npm/<name>` (`@` as `%40`) | `npm`, `<name>` |
| `go` | `pkg:golang/<module>` | `Go`, `<module>` |
| `pypi` | `pkg:pypi/<name>` | `PyPI`, `<name>` |

A gitlab-packages dependency's package name is `<project>:<vendor>/<name>`;
the purl names the composer package, so `pkg:composer/koh/sylius-passkey`
matches it on whichever project's registry it lives. Versions are compared
under the dependency's versioning with OSV's range walk (`SEMVER` and
`ECOSYSTEM` ranges, `versions` lists). A source that cannot be read is a
warning; the others still count. The withdrawal lists stay: they take a
version out of the releases, which an advisory does not.

### What the build shipped

A dependency pinup can see is a line; a build ships the module graph it
resolved. `artifactManifests` names the manifest of what a file's build
produced - a CycloneDX or SPDX SBOM, a Trivy report, a `go version -m`
list - and every component pinup can look up becomes a dependency of that
file: asked about advisories, carried into the consumer index for the
watch, and raised past a fix where `pin` says how the missing line is
written. One page describes it: [artifact manifests](artifact-manifests.md).

## A project's own release age

npm, pnpm and yarn can each be told to refuse a version younger than a
given age, except the packages the setting exempts. pinup reads every
such setting governing an npm manifest - in its directory or, for a
workspace member, the nearest file above it - and takes the longest that
does not exempt the package, if it is longer than its own
`minimumReleaseAge`:

| Tool | File | Setting | Unit | Exemptions |
|---|---|---|---|---|
| npm ≥ 11.10 | `.npmrc` | `min-release-age` | days | `min-release-age-exclude`: names, patterns; comma lists split |
| pnpm 10 (measured 10.34) | `.npmrc` | `minimum-release-age` | minutes | `minimum-release-age-exclude`: one entry per line |
| pnpm 10 and 11 (measured 10.34, 11.27) | `pnpm-workspace.yaml` | `minimumReleaseAge` | minutes | `minimumReleaseAgeExclude`: names, patterns, `name@1.2.3 \|\| 1.2.4` |
| yarn berry (measured 4.14) | `.yarnrc.yml` | `npmMinimalAgeGate` | minutes, or `h`/`d`/`w` | `npmPreapprovedPackages`: names, patterns, `name@range` |

| pinup's rules | project | applies |
|---|---|---|
| 3 days | 7 days | 7 days |
| 7 days | 7 days | 7 days |
| 14 days | 7 days | 14 days |
| 3 days | `.npmrc` 6 days, `pnpm-workspace.yaml` 8 days | 8 days |
| any | 7 days, package exempt | pinup's rules alone |

Every setting counts, whichever package manager the project actually
uses: what the repository wrote down is what it asked for, and holding a
release a little longer than one tool would is the direction that cannot
break a lock refresh. An exemption narrowed to versions covers those
versions only. Where no single version is in question yet - choosing the
candidate under `internalChecksFilter` - it covers none.

The age is the one both the candidate choice and the hold use, and the
hold names the file: `origin` `file:<path>`, pointer the setting
(`/min-release-age`, `/minimum-release-age`, `/minimumReleaseAge`,
`/npmMinimalAgeGate`), with `until` the moment the package manager will
install the version. It applies to security fixes too, which otherwise
carry no age - the package manager refuses the version whatever the
reason for proposing it. Lock-file maintenance stays exempt, as for any
age: the package manager applies its own policy while re-resolving
ranges. Other holds - approval, schedule, `allowedVersions`,
`enabled: false` - are unchanged and add up. A `pnpm-workspace.yaml` or
`.yarnrc.yml` whose age pinup cannot read is a plan warning, and no
floor.

Why it matters - measured on 2026-09-24 with a version 5.8 days old,
pinned exactly, under a seven-day age:

- **npm** 11.17 and 12.1 fail with `ETARGET` - unless another dependency
  peers on the pinned package, as every eslint config does. Then they
  resolve in a loop and never return
  ([npm/cli#9891](https://github.com/npm/cli/issues/9891)), and a lock
  refresh proposing such a version runs into its timeout (45 minutes in
  the estate's runner) in every schedule window until the version ages.
- **pnpm** 10.34 and 11.27 fail within two seconds with
  `ERR_PNPM_NO_MATURE_MATCHING_VERSION`.
- **yarn** 4.14 fails at once with `YN0016` ("quarantined").

Failing fast is kinder than looping, but either way the branch lands
nowhere. None of the three has an age by default. pnpm 11 reads its age
from `pnpm-workspace.yaml` only, not from `.npmrc` or package.json's
`pnpm` field. yarn classic (1.x), the only yarn pinup refreshes locks
with, has no age at all; a `.yarnrc.yml` age is honoured as the
project's stated wish.

## A project's scope registries

npm, pnpm and yarn 1 install a scoped package from the registry its
scope's `@scope:registry=<url>` line in `.npmrc` names. pinup looks a
scoped npm dependency up there too, reading the same `.npmrc` as the
release age above: the manifest's directory or the nearest one above it.
Without it a package that lives only in a private registry is asked at
registry.npmjs.org and answers 404.

The configuration keeps the last word. A manager's or a rule's
`registryUrls` wins over the `.npmrc`, and `overrideDatasource` clears
it. pinup reads nothing else from the file for this: not the default
`registry=` line (unscoped packages stay at registry.npmjs.org), not a
value that interpolates the environment (`${...}`), not a URL with
userinfo, and never an `_authToken` line. Whether a lookup carries a
token stays the host rules' decision, exactly as for a `registryUrls`
the repository writes (see [security](security.md#the-platform-credential)).
`pinup advise --repo` reports a scope registry reached over plaintext
under `sec/registry-http`.

## Custom managers

`customManagers` with `customType: regex` work as in Renovate: RE2
regular expressions with named groups (`depName`, `currentValue`,
`currentDigest`, `datasource`, `versioning`, `registryUrl`,
`packageName`, `extractVersion`), the `*Template` keys rendered with a
Handlebars subset (`{{{x}}}`, `{{#if}}`/`{{else}}`, `{{#if (equals a
"b")}}`), `matchStringsStrategy` `any` and `recursive` (`combination` is
refused, not ignored). A captured group beats its template.
`# renovate:` and `# pinup:` annotations are both read.

`customDatasources` with `defaultRegistryUrlTemplate`, `format` (`json`,
`plain`, `html`: every `<a href>` as a release string, the path as
written) and `transformTemplates` (a JSONata subset) work as in Renovate; the
platform token is never sent to a URL a repository configuration names
([security](security.md)).

## Environment

| Variable | Meaning |
|---|---|
| `PINUP_PLATFORM` | `gitlab` (default) or `github` |
| `PINUP_GITLAB_URL` / `CI_SERVER_URL` | the GitLab instance |
| `PINUP_GITLAB_TOKEN` / `GITLAB_TOKEN` | a personal access token (`api`, `write_repository`); `CI_JOB_TOKEN` when none is set (read-only) |
| `PINUP_GITHUB_URL` / `GITHUB_SERVER_URL` | the GitHub host; `github.com` when unset |
| `PINUP_GITHUB_TOKEN` / `GITHUB_TOKEN` | a token with `repo`, or a fine-grained one with contents, pull requests and issues read/write |
| `PINUP_REGISTRY_HOST` / `CI_REGISTRY` | the estate's container registry; the platform token is exchanged for a pull token there and nowhere else |
| `GITHUB_COM_TOKEN` | for `github-*` lookups and release notes, bound to `api.github.com` |
| `PINUP_GIT_NAME`, `PINUP_GIT_EMAIL` | who commits |
| `PINUP_SIGNING_FORMAT`, `PINUP_SIGNING_KEY` | `openpgp` or `ssh` and the key; unsigned only with the explicit word `none` |
| `PINUP_CACHE` | the lookup cache (bbolt) |
| `PINUP_ALLOWED_COMMANDS` | JSON array of anchored patterns a `postUpgradeTasks` command must match; the runner's decision, never a repository's |
| `PINUP_PLUGIN_ENV` | variables a task may see besides `PATH`, `LANG`, `TZ` |
| `PINUP_TASK_NETRC` | a `.netrc` written into each task's scratch `HOME` for a toolchain that fetches private modules; never a variable |
| `PINUP_EXECUTION_TIMEOUT` | minutes per task, counted from the moment it gets its slot |
| `PINUP_REPOSITORY_CONCURRENCY` | repositories a run works on at once (default 4) |
| `PINUP_TASK_CONCURRENCY` | tasks - lock refreshes, `postUpgradeTasks` - that run at once across all of them (default 2) |
| `PINUP_RUNNER_PROJECT` | the project repositories extend the runner configuration from |
| `PINUP_DASHBOARD_TITLE` | the operator's override of `dependencyDashboardTitle`; empty means the configuration names the issue |
| `PINUP_APK_VIEWS` | apk indexes served natively besides the public Wolfi repository: `{"custom.<name>": {"mirrors": [...], "arches": [...]}}`; each mirror's `withdrawn.json` is read too (see managers-and-datasources.md) |
| `PINUP_WITHDRAWN_IMAGES` | https URL of the installation's `withdrawn-images.json`: withdrawn image tags leave the docker releases, and a dependency on one is moved to the replacement as a security fix (see managers-and-datasources.md) |
| `PINUP_WITHDRAWN_IMAGES_SCOPE` | comma-separated registries or registry paths (`registry.example.org`, `registry.example.org/devops/images`) the image list speaks for even where it names no image. A list that withdraws nothing names no registry, so without a scope its images count as covered by nothing in the advisory coverage. Scope it to the images the list is maintained for - not to mirrors of external images on the same registry (0.62.0) |
| `PINUP_PRIVATE_HOSTS` | comma-separated hosts a lookup may reach on a private, loopback or link-local address - a self-hosted registry or mirror on one. Every other host that resolves to such an address is refused after DNS resolution, the cloud metadata endpoints included; the instance and the registry the environment names are admitted without being listed. `*` switches the guard off |
| `PINUP_WITHDRAWN_IMAGES_PUBKEY` | the PEM of the key the image list is signed with (`<url>.sig`, a cosign `sign-blob` signature as build-provenance's `sign-artifact` writes it), or `env://NAME` for the variable that holds it. The list drives the security fast path; with a key, who signed it decides whether it counts, not who may write the package |
| `PINUP_WITHDRAWN_IMAGES_PUBKEY_NEXT` | the next key during a key rotation, in the same forms (PEM or `env://NAME`); either value may also hold several PEM blocks. The list counts as signed when ANY configured key verifies it, so the verifier takes the next key before the signer switches. An `env://` reference here that names an empty or unset variable means no next key (emptying the slot ends a rotation). The digest follows the key's curve, as cosign and AWS KMS sign it: SHA-256 for P-256, SHA-384 for P-384, SHA-512 for P-521 |
| `PINUP_WITHDRAWN_IMAGES_SIGNATURE` | what a missing or failed signature means: `warn` (the default once a key is set - the list is used and the run says so), `require` (the list is refused, the run plans as if there were none), `off`. Without a key nothing is verified; `require` without a key is an error |
| `PINUP_PRIVATE_ADVISORIES` | the installation's own advisory feed in the OSV schema: comma-separated https URLs of an OSV export (`.zip`) or a `.json` document, or `file://` directories of records; runs and the advisory watch read it ([private advisories](#private-advisories)) |
