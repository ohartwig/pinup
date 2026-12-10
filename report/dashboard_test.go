// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/publish"
)

// Ticked boxes are read by their markers, unticked ones are not, and the
// all-at-once boxes lift a whole section.
func TestParseChecksReadsTickedBoxesOnly(t *testing.T) {
	body := `## Pending approval

 - [x] <!-- approve-branch=renovate/major-symfony -->fix(deps): update symfony packages to v8
 - [ ] <!-- approve-branch=renovate/major-laravel -->chore(deps): update laravel to v12
 - [ ] <!-- approve-all-pending-prs -->all

## Awaiting schedule

 - [X] <!-- unschedule-branch=renovate/lock-file-maintenance -->refresh
 - [x] <!-- create-all-awaiting-schedule-prs -->all

## Open

 - [x] <!-- rebase-branch=renovate/ci-components -->[update ci components](!12)
 - [x] <!-- retry-branch=renovate/npm -->update npm
`
	c := ParseChecks(body)
	if !c.Approve["renovate/major-symfony"] || c.Approve["renovate/major-laravel"] || c.ApproveAll {
		t.Errorf("approve: %+v", c)
	}
	if !c.Unschedule["renovate/lock-file-maintenance"] || !c.CreateAll {
		t.Errorf("schedule: %+v", c)
	}
	if !c.Rebase["renovate/ci-components"] || !c.Retry["renovate/npm"] || c.RebaseAll {
		t.Errorf("rebase: %+v", c)
	}
	if !c.Lifted("renovate/major-symfony", model.BlockDashboardApproval) || c.Lifted("renovate/major-laravel", model.BlockDashboardApproval) {
		t.Error("Lifted must follow the approve box")
	}
	if !c.Lifted("renovate/anything", model.BlockSchedule) {
		t.Error("create-all lifts every schedule hold")
	}
	if c.Lifted("renovate/major-symfony", model.BlockMinimumReleaseAge) {
		t.Error("an approval does not lift a release age")
	}
	if !c.Any() || ParseChecks("nothing ticked").Any() {
		t.Error("Any")
	}
}

// The dashboard says what is held and why, with a box where a box can lift
// it, what is open with a rebase box, what failed with a retry box, and
// every dependency seen - and never a box that is already ticked.
func TestDashboardSectionsAndBoxes(t *testing.T) {
	now := time.Date(2026, 9, 13, 8, 0, 0, 0, time.UTC)
	dep := model.Dependency{Manager: "composer", File: "composer.json", DepName: "symfony/console", CurrentValue: "^7.4", Datasource: "packagist", CustomManager: model.NoCustomManager}
	dep.Locus = model.Locus{DigestStart: model.NoDigest, DigestEnd: model.NoDigest}
	n := 0
	mk := func(name string, typ model.UpdateType, blocks ...model.Block) (model.Update, model.Branch) {
		n++
		// Distinct targets, so each update has a key of its own.
		u := model.Update{DepKey: dep.Key(), Dep: dep, NewValue: "^8." + string(rune('0'+n)), NewVersion: "8.0.0", Type: typ, Blocks: blocks, TimeSource: model.TimeUnknown}
		if len(blocks) > 0 {
			u.SuppressedBy = blocks[0].Reason
		}
		b := model.Branch{Name: name, Title: "chore(deps): update " + name, UpdateKeys: []string{u.Key()}, SuppressedBy: u.SuppressedBy}
		return u, b
	}
	u1, b1 := mk("renovate/major-symfony", model.UpdateMajor, model.Block{Reason: model.BlockDashboardApproval})
	u2, b2 := mk("renovate/lock-file-maintenance", model.UpdateLockFileMaintenance, model.Block{Reason: model.BlockSchedule, Until: now.Add(3 * time.Hour)})
	u3, b3 := mk("renovate/npm", model.UpdateMinor, model.Block{Reason: model.BlockMinimumReleaseAge, Until: now.Add(48 * time.Hour)})
	u4, b4 := mk("renovate/ci-components", model.UpdateMinor)
	u5, b5 := mk("renovate/failed", model.UpdateMinor)
	u6, b6 := mk("renovate/tasked", model.UpdateMinor, model.Block{Reason: model.BlockTaskRefused, Note: "command \"x\" is not on the allowedCommands list",
		Org: model.Origin{Source: "file:renovate.json", Rule: 3}, Until: now.Add(5 * time.Hour)})
	u7, b7 := mk("renovate/lock-current", model.UpdateLockFileMaintenance, model.Block{Reason: model.BlockNothingToRefresh, Note: "the lock file is current"})
	plan := &model.Plan{
		PinupVersion: "test", Repo: model.RepoRef{Path: "a/b"},
		Deps: []model.Dependency{dep},
		// u4 twice: the same include read from two places shares a key
		// and is listed once (measured: lint-tools in pinup's own file).
		Updates:  []model.Update{u1, u2, u3, u4, u5, u6, u4, u7},
		Branches: []model.Branch{b1, b2, b3, b4, b5, b6, b7},
		Warnings: []model.Warning{{Stage: "lookup", Msg: "x could not be reached"}},
	}
	states := map[string]BranchState{
		"renovate/ci-components": {Action: "created", MRIID: 12},
		"renovate/failed":        {Action: "failed", Message: "push: rejected"},
	}
	open := []publish.MergeRequest{{IID: 12, SourceBranch: "renovate/ci-components", State: "opened"}}
	body := Dashboard(plan, states, open, now)
	for _, want := range []string{
		"## Repository problems", "x could not be reached",
		"## Pending approval", "- [ ] <!-- approve-branch=renovate/major-symfony -->", "approve-all-pending-prs",
		"## Awaiting schedule", "- [ ] <!-- unschedule-branch=renovate/lock-file-maintenance -->", "(opens 2026-09-13 11:00 UTC)",
		"## Awaiting release age", "- [ ] <!-- approvePr-branch=renovate/npm -->", "old enough 2026-09-15",
		"## Held", "taskRefused: command \"x\"",
		// The rule that holds it and when it lifts, as the plan carries them.
		"held by packageRules[3] (file:renovate.json)", "lifts 2026-09-13 13:00 UTC",
		"## Errored", "- [ ] <!-- retry-branch=renovate/failed -->", "push: rejected",
		"## Open", "- [ ] <!-- rebase-branch=renovate/ci-components -->[chore(deps): update renovate/ci-components](!12)",
		"## Detected dependencies", "<details><summary>composer (1)</summary>", "`symfony/console ^7.4` → [Updates: `^8.1`, `^8.2`, `^8.3`, `^8.4`, `^8.5`, `^8.6`, `^8.7`]",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("dashboard lacks %q\n%s", want, body)
		}
	}
	// A maintenance whose lock was current is done, not held: nothing to
	// list, nothing to tick.
	if strings.Contains(body, "renovate/lock-current") || strings.Contains(body, "nothingToRefresh") {
		t.Error("a lock found current is listed as held")
	}
	if strings.Contains(body, "[x]") {
		t.Error("a rendered dashboard has no ticked box")
	}
	if ParseChecks(body).Any() {
		t.Error("a fresh dashboard reads as nothing ticked")
	}
}

// The coverage scan's findings are listed where the owners read, capped,
// and a plan without any - or run without the scan - shows no section.
func TestDashboardListsUnmanagedPins(t *testing.T) {
	now := time.Date(2026, 9, 25, 8, 0, 0, 0, time.UTC)
	plan := &model.Plan{PinupVersion: "test", Repo: model.RepoRef{Path: "a/b"}}
	if body := Dashboard(plan, nil, nil, now); strings.Contains(body, "Not updated by anything") {
		t.Errorf("a plan without unmanaged pins has the section:\n%s", body)
	}
	for i := range unmanagedShown + 2 {
		plan.Unmanaged = append(plan.Unmanaged, model.Unmanaged{File: "compose.yaml", Line: 10 + i, Value: "0.29.0"})
	}
	body := Dashboard(plan, nil, nil, now)
	for _, want := range []string{"## Not updated by anything", "- `compose.yaml:10` `0.29.0`", "pinup: coverage-ignore", "… and 2 more in the plan"} {
		if !strings.Contains(body, want) {
			t.Errorf("dashboard lacks %q\n%s", want, body)
		}
	}
	if strings.Contains(body, fmt.Sprintf("compose.yaml:%d`", 10+unmanagedShown)) {
		t.Errorf("the list is not capped at %d", unmanagedShown)
	}
	if ParseChecks(body).Any() {
		t.Error("the section added a box that reads as ticked")
	}
}

// What allowedVersions keeps out is shown on the dependency's line: next to
// the update the rule admits, or on its own where the rule admits nothing
// newer. "up to date" stays bare.
func TestDashboardNamesWhatAllowedVersionsKeepsOut(t *testing.T) {
	now := time.Date(2026, 9, 26, 8, 0, 0, 0, time.UTC)
	held := `held by allowedVersions "/^8\.2\./" (packageRules[12]): 2 newer releases excluded, the newest 8.4.2`
	beside := model.Dependency{Manager: "dockerfile", File: "Dockerfile", DepName: "php", CurrentValue: "8.2.30", Datasource: "docker", HeldBack: held}
	alone := model.Dependency{Manager: "dockerfile", File: "Dockerfile", DepName: "node", CurrentValue: "22.1.0", Datasource: "docker", SkipReason: held}
	current := model.Dependency{Manager: "dockerfile", File: "Dockerfile", DepName: "go", CurrentValue: "1.27.0", Datasource: "docker", SkipReason: "up to date: none of 3 releases is newer than 1.27.0"}
	plan := &model.Plan{PinupVersion: "test", Repo: model.RepoRef{Path: "a/b"},
		Deps:    []model.Dependency{beside, alone, current},
		Updates: []model.Update{{DepKey: beside.Key(), Dep: beside, NewValue: "8.2.31", NewVersion: "8.2.31", Type: model.UpdatePatch}}}
	body := Dashboard(plan, nil, nil, now)
	for _, want := range []string{
		"`php 8.2.30` → [Updates: `8.2.31`] — " + held,
		"`node 22.1.0` — " + held,
		" - `go 1.27.0`\n",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("dashboard lacks %q\n%s", want, body)
		}
	}
}

// A dependency on a withdrawn version says so on its dashboard line and in
// the plan report's advisories table, with the ids and the replacement.
func TestWithdrawnVersionIsNamed(t *testing.T) {
	d := model.Dependency{DepName: "grafana-alloy", Manager: "dockerfile", File: "Containerfile", CurrentValue: "1.19.2-r6", CustomManager: model.NoCustomManager,
		VulnerabilityBound: "1.20.0-r0",
		Advisories:         []model.Advisory{{ID: "CVE-2026-33997", Fixed: "1.20.0-r0", Withdrawn: true}}}
	plan := &model.Plan{Deps: []model.Dependency{d}}
	want := "withdrawn: CVE-2026-33997, replacement 1.20.0-r0"
	if got := Dashboard(plan, nil, nil, time.Unix(0, 0)); !strings.Contains(got, want) {
		t.Errorf("dashboard does not name the withdrawal:\n%s", got)
	}
	if got := Markdown(plan); !strings.Contains(got, want) {
		t.Errorf("plan report does not name the withdrawal:\n%s", got)
	}
}

// A chart vendor's repository advisory is linked on the dashboard line and
// in the plan report's table - fixed or not: without a fix it is the only
// place the finding shows.
func TestRepositoryAdvisoryIsLinked(t *testing.T) {
	const url = "https://github.com/grafana-community/helm-charts/security/advisories/GHSA-jmcf-mrh6-hp33"
	d := model.Dependency{DepName: "loki", Manager: "regex", File: "charts/catalog.txt", CurrentValue: "21.4.1",
		Advisories: []model.Advisory{{ID: "GHSA-jmcf-mrh6-hp33", Severity: "MEDIUM", URL: url}}}
	plan := &model.Plan{Deps: []model.Dependency{d}}
	if got, want := Dashboard(plan, nil, nil, time.Unix(0, 0)), "advisories: [GHSA-jmcf-mrh6-hp33]("+url+") (MEDIUM)"; !strings.Contains(got, want) {
		t.Errorf("dashboard does not link the advisory:\n%s", got)
	}
	if got, want := Markdown(plan), "[GHSA-jmcf-mrh6-hp33]("+url+")"; !strings.Contains(got, want) {
		t.Errorf("plan report does not link the advisory:\n%s", got)
	}
}

// An exploited CVE is listed first after the problems, with where its fix
// stands; a major fix says so, a dependency without a fix branch says why,
// and a plan without a KEV mark has no section.
func TestDashboardListsExploitedVulnerabilities(t *testing.T) {
	now := time.Date(2026, 10, 4, 8, 0, 0, 0, time.UTC)
	kev := &model.Exploited{CVE: "CVE-2021-44228", DateAdded: "2021-12-10", DueDate: "2021-12-24", Ransomware: "Known"}
	log4j := model.Dependency{Manager: "maven", File: "pom.xml", DepName: "log4j-core", CurrentValue: "2.14.1", Datasource: "maven", CustomManager: model.NoCustomManager,
		Advisories: []model.Advisory{{ID: "GHSA-jfh8-c2jp-5v3q", Exploited: kev}}}
	stale := model.Dependency{Manager: "npm", File: "package.json", DepName: "abandoned", CurrentValue: "1.0.0", Datasource: "npm", CustomManager: model.NoCustomManager,
		SkipReason: "vulnerable (GHSA-x): no release at or above the fix version 2.0.0", Advisories: []model.Advisory{{ID: "GHSA-x", Exploited: &model.Exploited{CVE: "CVE-2026-0002", DateAdded: "2026-10-01"}}}}
	fix := model.Update{DepKey: log4j.Key(), Dep: log4j, NewValue: "3.0.0", Type: model.UpdateMajor, SecurityFix: true}
	routine := model.Update{DepKey: log4j.Key(), Dep: log4j, NewValue: "2.14.2", Type: model.UpdatePatch}
	plan := &model.Plan{PinupVersion: "test", Repo: model.RepoRef{Path: "a/b"},
		Deps:    []model.Dependency{log4j, stale},
		Updates: []model.Update{fix, routine},
		Branches: []model.Branch{
			{Name: "pinup/log4j-vulnerability", Title: "fix(deps): update log4j-core to 3.0.0 [SECURITY]", UpdateKeys: []string{fix.Key()}},
			{Name: "pinup/log4j-2.x", Title: "chore(deps): update log4j-core to 2.14.2", UpdateKeys: []string{routine.Key()}},
		},
	}
	open := []publish.MergeRequest{{IID: 7, SourceBranch: "pinup/log4j-vulnerability", State: "opened"}}
	body := Dashboard(plan, nil, open, now)
	for _, want := range []string{
		"## Known exploited vulnerabilities",
		"🚨 fix(deps): update log4j-core to 3.0.0 [SECURITY] — CVE-2021-44228 (KEV since 2021-12-10, due 2021-12-24, used by ransomware) · open !7 · **major update**",
		"🚨 `abandoned` 1.0.0 — CVE-2026-0002 · no fix branch: vulnerable (GHSA-x): no release at or above the fix version 2.0.0",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("dashboard lacks %q\n%s", want, body)
		}
	}
	if strings.Contains(body, "🚨 chore(deps): update log4j-core to 2.14.2") {
		t.Error("the ordinary bump of the same dependency is listed as the fix")
	}
	if strings.Index(body, "## Known exploited") > strings.Index(body, "## Open") {
		t.Error("the KEV section must come before the open requests")
	}
	plan.Deps[0].Advisories[0].Exploited, plan.Deps[1].Advisories[0].Exploited = nil, nil
	plan.Updates[0].Dep.Advisories[0].Exploited = nil
	if body := Dashboard(plan, nil, open, now); strings.Contains(body, "Known exploited") {
		t.Errorf("no KEV mark, yet a section:\n%s", body)
	}
}

// A failed branch's message is what a task wrote to stderr or what git or
// the platform answered - text the scanned repository controls. It stays
// on its list line: a newline in it would start a line of the issue the
// bot writes, where a quick action lives (AUD-007).
func TestDashboardKeepsMessagesAndTitlesOnTheirLine(t *testing.T) {
	now := time.Date(2026, 10, 16, 8, 0, 0, 0, time.UTC)
	dep := model.Dependency{Manager: "npm", File: "package.json", DepName: "left-pad", CurrentValue: "1.0.0", Datasource: "npm", CustomManager: model.NoCustomManager}
	dep.Locus = model.Locus{DigestStart: model.NoDigest, DigestEnd: model.NoDigest}
	u := model.Update{DepKey: dep.Key(), Dep: dep, NewValue: "1.1.0", NewVersion: "1.1.0", Type: model.UpdateMinor, TimeSource: model.TimeUnknown}
	br := model.Branch{Name: "renovate/left-pad", Title: "chore(deps): update left-pad\n/approve", UpdateKeys: []string{u.Key()}}
	plan := &model.Plan{PinupVersion: "test", Repo: model.RepoRef{Path: "a/b"}, Deps: []model.Dependency{dep}, Updates: []model.Update{u}, Branches: []model.Branch{br}}
	states := map[string]BranchState{br.Name: {Action: "failed", Message: "task: exit 1\n/merge\n/label ~x"}}
	body := Dashboard(plan, states, nil, now)
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(strings.TrimLeft(line, " \t"), "/") {
			t.Errorf("a line of the dashboard starts with a slash: %q", line)
		}
	}
	if !strings.Contains(body, "task: exit 1 /merge /label ~x") {
		t.Errorf("the message is not kept on its line:\n%s", body)
	}
}

// A request the platform will merge once its pipeline passes says so on
// its line: pinup's own merge starts no run, so the dashboard can lag the
// merge by up to a full scan, and "open" on a merged request read as a
// mistake. A request not armed keeps the plain line, and a dashboard
// without an armed request carries no legend.
func TestDashboardMarksArmedRequests(t *testing.T) {
	now := time.Date(2026, 11, 13, 8, 0, 0, 0, time.UTC)
	plan := &model.Plan{
		PinupVersion: "test", Repo: model.RepoRef{Path: "a/b"},
		Branches: []model.Branch{
			{Name: "pinup/lock-file-maintenance", Title: "chore(deps): refresh lock file"},
			{Name: "pinup/major-vite", Title: "chore(deps): update vite to v8"},
		},
	}
	open := []publish.MergeRequest{
		{IID: 248, SourceBranch: "pinup/lock-file-maintenance", State: "opened", Automerge: true},
		{IID: 249, SourceBranch: "pinup/major-vite", State: "opened"},
	}
	body := Dashboard(plan, nil, open, now)
	for _, want := range []string{
		"[chore(deps): refresh lock file](!248) — merges automatically when green\n",
		"[chore(deps): update vite to v8](!249)\n",
		"_Merges automatically when green_:",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("dashboard lacks %q\n%s", want, body)
		}
	}
	open[0].Automerge = false
	if body := Dashboard(plan, nil, open, now); strings.Contains(body, "automatically") {
		t.Errorf("no request is armed, yet the dashboard says one merges automatically:\n%s", body)
	}
}
