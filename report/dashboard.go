// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/ohartwig/pinup/markdown"
	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/publish"
)

// The dashboard is one issue per repository that says what pinup holds and
// why, what it opened, and what it saw - and takes instructions back the
// way people already give them: a task-list checkbox. Ticking one edits the
// issue's description; the next run reads the description before planning,
// acts on the ticked boxes and writes the issue back with the boxes clear.
//
// The markers are the ones Renovate's dashboard carries in its description
// (`<!-- approve-branch=… -->`), a format people tick without reading, and
// one the shadow comparison can read off Renovate's issues as well. What
// pinup adds is the "Held" section: every held branch with its reason and
// its thaw time, which the plan knows and a dashboard should say.

// Checks are the boxes ticked on the dashboard since the last run.
type Checks struct {
	Approve    map[string]bool // approve-branch=<branch>: create a branch awaiting dashboard approval
	Unschedule map[string]bool // unschedule-branch=<branch>: create it outside its schedule
	ApprovePR  map[string]bool // approvePr-branch=<branch>: create it before its release age is reached
	Rebase     map[string]bool // rebase-branch=<branch>: push the branch again even if unchanged
	Retry      map[string]bool // retry-branch=<branch>: a failed branch, tried again with a fresh push
	ApproveAll bool
	CreateAll  bool
	RebaseAll  bool
}

// Lifted reports whether a hold of the given reason on the branch is lifted
// by a ticked box.
func (c Checks) Lifted(branch string, reason model.BlockReason) bool {
	switch reason {
	case model.BlockDashboardApproval:
		return c.ApproveAll || c.Approve[branch]
	case model.BlockSchedule:
		return c.CreateAll || c.Unschedule[branch]
	case model.BlockMinimumReleaseAge:
		return c.ApprovePR[branch]
	}
	return false
}

// Any reports whether anything was ticked.
func (c Checks) Any() bool {
	return c.ApproveAll || c.CreateAll || c.RebaseAll || len(c.Approve)+len(c.Unschedule)+len(c.ApprovePR)+len(c.Rebase)+len(c.Retry) > 0
}

var tickedRE = regexp.MustCompile(`(?m)^\s*- \[[xX]\] <!-- ([a-zA-Z-]+)(?:=(\S+?))? -->`)

// ParseChecks reads the ticked boxes out of a dashboard description.
func ParseChecks(description string) Checks {
	c := Checks{Approve: map[string]bool{}, Unschedule: map[string]bool{}, ApprovePR: map[string]bool{}, Rebase: map[string]bool{}, Retry: map[string]bool{}}
	for _, m := range tickedRE.FindAllStringSubmatch(description, -1) {
		switch m[1] {
		case "approve-branch":
			c.Approve[m[2]] = true
		case "unschedule-branch":
			c.Unschedule[m[2]] = true
		case "approvePr-branch":
			c.ApprovePR[m[2]] = true
		case "rebase-branch":
			c.Rebase[m[2]] = true
		case "retry-branch":
			c.Retry[m[2]] = true
		case "approve-all-pending-prs":
			c.ApproveAll = true
		case "create-all-awaiting-schedule-prs":
			c.CreateAll = true
		case "rebase-all-open-prs":
			c.RebaseAll = true
		}
	}
	return c
}

// BranchState is what the run did with one branch, as much as the dashboard
// shows: the action, the merge request and a message for failures.
type BranchState struct {
	Action  string // "created", "updated", "unchanged", "held", "failed"
	MRIID   int
	Message string
}

// Dashboard renders the issue body for a plan and what the run did with it.
// open are the merge requests under the prefix that are open now.
func Dashboard(plan *model.Plan, states map[string]BranchState, open []publish.MergeRequest, now time.Time) string {
	return DashboardWithin(plan, states, open, now, DashboardBudget{}).Body
}

// DashboardBudget bounds the size of a dashboard: what the platform takes
// in an issue description, with room to spare. GitLab refuses a
// description over 1 MiB, GitHub a body over 65536 characters - and a
// refused write leaves the issue as it was, so the boxes ticked there are
// never read back: on 2026-10-29 devops/rpm-packages' dashboard grew to
// 1.11 MiB (5892 components of 40 artifact manifests, 95 % of it) and its
// approvals, rebases and release-age overrides stopped working for two
// weeks.
type DashboardBudget struct {
	// Bytes is the most the body may carry; zero is no bound.
	Bytes int
	// FullList names where the full dependency list is, for the line that
	// says the dashboard condensed it: the plan report of the run.
	FullList string
}

// Detail is how much of the detected dependencies a dashboard spells out.
// The sections with boxes are never what gives: they are the dashboard's
// reason to exist.
type Detail int

const (
	// DetailFull lists every dependency on a line of its own.
	DetailFull Detail = iota
	// DetailNotable lists the components of artifact manifests only where
	// there is something to say about one - an update, an advisory, a
	// withdrawn version - and counts the rest.
	DetailNotable
	// DetailCounts lists managers and files with their counts, no
	// dependency.
	DetailCounts
	// DetailCut leaves the detected dependencies out and cuts what remains
	// at the last line that fits. Only a dashboard whose boxes alone
	// exceed the budget comes to this.
	DetailCut
)

func (d Detail) String() string {
	switch d {
	case DetailFull:
		return "full"
	case DetailNotable:
		return "notable components only"
	case DetailCounts:
		return "counts only"
	}
	return "cut"
}

// Fitted is a dashboard rendered within a budget.
type Fitted struct {
	Body string
	// Untrimmed is the size of the body at full detail, in bytes.
	Untrimmed int
	// Detail is the level the body was rendered at.
	Detail Detail
}

// DashboardWithin renders the dashboard at the most detail that fits the
// budget: every dependency, then the notable components of artifact
// manifests, then counts. Each step is a pure function of the plan, so two
// runs over one plan write one body and the issue does not churn.
func DashboardWithin(plan *model.Plan, states map[string]BranchState, open []publish.MergeRequest, now time.Time, budget DashboardBudget) Fitted {
	var head strings.Builder
	head.WriteString("This issue lists pinup updates and detected dependencies. A ticked box is read on the next run and cleared.\n\n")
	s := sortBranches(plan, states, open)
	for _, section := range []func(*strings.Builder){
		s.problems, s.exploited, s.unmanaged, s.pending, s.scheduled, s.aged, s.otherHeld, s.errored, s.opened, s.actionable,
	} {
		section(&head)
	}
	foot := fmt.Sprintf("---\n\n*pinup %s, %s*\n", plan.PinupVersion, now.UTC().Format("2006-01-02 15:04 UTC"))
	render := func(d Detail) string {
		var b strings.Builder
		b.WriteString(head.String())
		s.detected(&b, d, budget.FullList)
		b.WriteString(foot)
		return b.String()
	}
	full := render(DetailFull)
	if budget.Bytes <= 0 || len(full) <= budget.Bytes {
		return Fitted{Body: full, Untrimmed: len(full), Detail: DetailFull}
	}
	for _, d := range []Detail{DetailNotable, DetailCounts} {
		if body := render(d); len(body) <= budget.Bytes {
			return Fitted{Body: body, Untrimmed: len(full), Detail: d}
		}
	}
	return Fitted{Body: cut(head.String(), foot, budget), Untrimmed: len(full), Detail: DetailCut}
}

// cut keeps the head up to the last whole line that leaves room for the
// note and the footer. A box cut in half would be a box nobody can tick,
// or worse, one whose marker names a different branch.
func cut(head, foot string, budget DashboardBudget) string {
	note := fmt.Sprintf("\n**This dashboard is cut short to stay within the platform's size limit; the detected dependencies and anything below this line are in %s.**\n\n", fullList(budget.FullList))
	room := budget.Bytes - len(note) - len(foot)
	if room < 0 {
		room = 0
	}
	if len(head) > room {
		head = head[:strings.LastIndexByte(head[:room], '\n')+1]
	}
	return head + note + foot
}

func fullList(where string) string {
	return cmp.Or(where, "the run's plan report")
}

// heldBranch is a branch the run holds, with the block that names why.
type heldBranch struct {
	branch model.Branch
	block  model.Block
}

// sections is the plan's branches sorted into the dashboard's sections.
type sections struct {
	plan   *model.Plan
	states map[string]BranchState
	byMR   map[string]publish.MergeRequest

	pendingApproval, awaitingSchedule, awaitingAge, heldOtherwise []heldBranch
	failed, open, planned                                         []model.Branch
}

// sortBranches places every branch in exactly one section: open when its
// merge request exists, errored when the run failed on it, planned when
// it is actionable but not open, else the section its hold names.
func sortBranches(plan *model.Plan, states map[string]BranchState, open []publish.MergeRequest) *sections {
	s := &sections{plan: plan, states: states, byMR: map[string]publish.MergeRequest{}}
	for _, m := range open {
		s.byMR[m.SourceBranch] = m
	}
	updates := map[string]model.Update{}
	for _, u := range plan.Updates {
		updates[u.Key()] = u
	}
	for _, br := range plan.Branches {
		st, ran := states[br.Name]
		if _, ok := s.byMR[br.Name]; ok && br.SuppressedBy == "" {
			s.open = append(s.open, br)
			continue
		}
		if ran && st.Action == "failed" {
			s.failed = append(s.failed, br)
			continue
		}
		if br.SuppressedBy == "" {
			s.planned = append(s.planned, br)
			continue
		}
		h := heldBranch{br, firstBlock(br, updates)}
		switch br.SuppressedBy {
		case model.BlockNothingToRefresh:
			// A maintenance that found the lock current is not held by
			// anything a reader could lift; it is done. Listing it every
			// night as "held" would name a problem where there is none.
			continue
		case model.BlockDashboardApproval:
			s.pendingApproval = append(s.pendingApproval, h)
		case model.BlockSchedule:
			s.awaitingSchedule = append(s.awaitingSchedule, h)
		case model.BlockMinimumReleaseAge:
			s.awaitingAge = append(s.awaitingAge, h)
		default:
			s.heldOtherwise = append(s.heldOtherwise, h)
		}
	}
	return s
}

func (s *sections) problems(b *strings.Builder) {
	if len(s.plan.Warnings) == 0 {
		return
	}
	b.WriteString("## Repository problems\n\n")
	n := 0
	for _, w := range s.plan.Warnings {
		if strings.Contains(w.Msg, "has no effect") {
			continue
		}
		n++
		if n > 20 {
			fmt.Fprintf(b, " - … and %d more in the plan\n", len(s.plan.Warnings)-20)
			break
		}
		fmt.Fprintf(b, " - ⚠️ %s%s\n", where(w), w.Msg)
	}
	b.WriteString("\n")
}

// exploited lists every dependency with an advisory CISA's Known Exploited
// Vulnerabilities catalog names, first after the problems: what someone is
// exploiting, and where its fix stands - open, planned, held and why, or no
// fix at all. A fix that is a major update says so here; it is opened, not
// held, and the reader is the check a major deserves.
func (s *sections) exploited(b *strings.Builder) {
	var rows []string
	covered := map[string]bool{}
	byKey := map[string]model.Update{}
	for _, u := range s.plan.Updates {
		byKey[u.Key()] = u
	}
	for _, br := range s.plan.Branches {
		var cves []string
		major := false
		for _, k := range br.UpdateKeys {
			u, ok := byKey[k]
			if !ok || !u.SecurityFix {
				continue
			}
			for _, c := range u.Dep.ExploitedCVEs() {
				if !slices.Contains(cves, c) {
					cves = append(cves, c)
				}
			}
			if len(u.Dep.ExploitedCVEs()) > 0 {
				covered[u.DepKey] = true
				major = major || u.Type == model.UpdateMajor
			}
		}
		if len(cves) == 0 {
			continue
		}
		state := "planned"
		switch m, open := s.byMR[br.Name]; {
		case open && br.SuppressedBy == "":
			state = fmt.Sprintf("open !%d%s", m.IID, armedNote(m))
		case s.states[br.Name].Action == "failed":
			state = "failed: " + markdown.Line(s.states[br.Name].Message)
		case br.SuppressedBy != "":
			state = "held: " + string(br.SuppressedBy)
		}
		line := fmt.Sprintf(" - 🚨 %s — %s%s · %s", markdown.Line(br.Title), strings.Join(cves, ", "), exploitedSince(s.plan.Updates, br.UpdateKeys), state)
		if major {
			line += " · **major update**: opened at once, review before merging"
		}
		rows = append(rows, line)
	}
	for _, d := range s.plan.Deps {
		cves := d.ExploitedCVEs()
		if len(cves) == 0 || covered[d.Key()] {
			continue
		}
		why := d.SkipReason
		if why == "" {
			why = "no fix planned"
		}
		rows = append(rows, fmt.Sprintf(" - 🚨 `%s` %s — %s · no fix branch: %s", d.DepName, d.CurrentValue, strings.Join(cves, ", "), why))
	}
	if len(rows) == 0 {
		return
	}
	b.WriteString("## Known exploited vulnerabilities\n\nCISA lists these CVEs as exploited in the wild (KEV catalog). Their fixes are planned before every other update, wait for no release age, limit or approval, and carry the `security:kev` label.\n\n")
	for _, r := range rows {
		b.WriteString(r + "\n")
	}
	b.WriteString("\n")
}

// exploitedSince names when CISA listed the branch's first exploited CVE
// and the due date it set: " (KEV since 2026-10-02, due 2026-10-05)".
func exploitedSince(updates []model.Update, keys []string) string {
	for _, u := range updates {
		if !slices.Contains(keys, u.Key()) {
			continue
		}
		for _, a := range u.Dep.Advisories {
			if e := a.Exploited; e != nil {
				out := " (KEV since " + e.DateAdded
				if e.DueDate != "" {
					out += ", due " + e.DueDate
				}
				if e.Ransomware == "Known" {
					out += ", used by ransomware"
				}
				return out + ")"
			}
		}
	}
	return ""
}

// unmanagedShown caps the list; the plan keeps every entry.
const unmanagedShown = 30

// unmanaged lists the pins the coverage scan found: versions in the
// repository that no merge request will ever move, because nothing reads
// them. Without a line here they rot silently - the dashboard is the one
// page the repository's owners read, the plan is not.
func (s *sections) unmanaged(b *strings.Builder) {
	if len(s.plan.Unmanaged) == 0 {
		return
	}
	b.WriteString("## Not updated by anything\n\n")
	b.WriteString("These versions are pinned here and no manager or annotation reads them, so no merge request will move them. " +
		"Put a `# renovate: datasource=… depName=…` annotation directly above the line, enable the manager for the file, " +
		"or mark a pin that stays on purpose `pinup: coverage-ignore`.\n\n")
	for i, u := range s.plan.Unmanaged {
		if i == unmanagedShown {
			fmt.Fprintf(b, " - … and %d more in the plan\n", len(s.plan.Unmanaged)-unmanagedShown)
			break
		}
		fmt.Fprintf(b, " - `%s:%d` `%s`\n", u.File, u.Line, u.Value)
	}
	b.WriteString("\n")
}

func (s *sections) pending(b *strings.Builder) {
	if len(s.pendingApproval) == 0 {
		return
	}
	b.WriteString("## Pending approval\n\nThese branches wait for approval. Tick a box to create the merge request on the next run.\n\n")
	for _, h := range s.pendingApproval {
		fmt.Fprintf(b, " - [ ] <!-- approve-branch=%s -->%s\n", h.branch.Name, h.branch.Title)
	}
	b.WriteString(" - [ ] <!-- approve-all-pending-prs -->🔐 **Create all pending approval merge requests at once** 🔐\n\n")
}

func (s *sections) scheduled(b *strings.Builder) {
	if len(s.awaitingSchedule) == 0 {
		return
	}
	b.WriteString("## Awaiting schedule\n\nThese updates wait for their window. Tick a box to create the merge request on the next run regardless.\n\n")
	for _, h := range s.awaitingSchedule {
		until := ""
		if !h.block.Until.IsZero() {
			until = fmt.Sprintf(" (opens %s)", h.block.Until.UTC().Format("2006-01-02 15:04 UTC"))
		}
		fmt.Fprintf(b, " - [ ] <!-- unschedule-branch=%s -->%s%s\n", h.branch.Name, h.branch.Title, until)
	}
	b.WriteString(" - [ ] <!-- create-all-awaiting-schedule-prs -->🔐 **Create all awaiting-schedule merge requests at once** 🔐\n\n")
}

func (s *sections) aged(b *strings.Builder) {
	if len(s.awaitingAge) == 0 {
		return
	}
	b.WriteString("## Awaiting release age\n\nThese releases are younger than the configured minimum age. Tick a box to create the merge request now.\n\n")
	for _, h := range s.awaitingAge {
		until := ""
		if !h.block.Until.IsZero() {
			until = fmt.Sprintf(" (old enough %s)", h.block.Until.UTC().Format("2006-01-02 15:04 UTC"))
		}
		fmt.Fprintf(b, " - [ ] <!-- approvePr-branch=%s -->%s%s\n", h.branch.Name, h.branch.Title, until)
	}
	b.WriteString("\n")
}

func (s *sections) otherHeld(b *strings.Builder) {
	if len(s.heldOtherwise) == 0 {
		return
	}
	b.WriteString("## Held\n\nThese branches are held for a reason no box lifts; the plan names it.\n\n")
	for _, h := range s.heldOtherwise {
		note := string(h.branch.SuppressedBy)
		if h.block.Note != "" {
			note += ": " + h.block.Note
		}
		// The three things a held update carries in the plan, not one:
		// the reason, the rule that holds it, and when it lifts. Without
		// the rule a reader cannot tell a limit from a pin from a
		// disabled update without opening the plan artefact.
		note += " · held by " + heldBy(h.block.Org)
		if !h.block.Until.IsZero() {
			note += " · lifts " + h.block.Until.UTC().Format("2006-01-02 15:04 UTC")
		}
		fmt.Fprintf(b, " - %s — %s\n", h.branch.Title, note)
	}
	b.WriteString("\n")
}

// heldBy names where a block comes from: the rule and the file or preset it
// sits in, or the configuration key when no rule is involved.
func heldBy(o model.Origin) string {
	switch {
	case o.Rule != model.NoRule && o.Source != "":
		return fmt.Sprintf("packageRules[%d] (%s)", o.Rule, o.Source)
	case o.Rule != model.NoRule:
		return fmt.Sprintf("packageRules[%d]", o.Rule)
	case o.Source != "":
		return o.Source
	}
	return "—"
}

func (s *sections) errored(b *strings.Builder) {
	if len(s.failed) == 0 {
		return
	}
	b.WriteString("## Errored\n\nThese updates ran into an error and are retried next run. Tick a box to push the branch again from scratch.\n\n")
	// The message is what a task wrote to stderr, or what git or the
	// platform answered: text from the scanned repository or its
	// toolchain, kept to the line it is listed on. A newline in it would
	// start a line of its own in an issue the bot writes - where a quick
	// action lives (AUD-007).
	for _, br := range s.failed {
		fmt.Fprintf(b, " - [ ] <!-- retry-branch=%s -->%s — %s\n", br.Name, markdown.Line(br.Title), markdown.Line(s.states[br.Name].Message))
	}
	b.WriteString("\n")
}

func (s *sections) opened(b *strings.Builder) {
	if len(s.open) == 0 {
		return
	}
	b.WriteString("## Open\n\nThese merge requests exist. Tick a box to rebase one on the next run.\n\n")
	armed := false
	for _, br := range s.open {
		m := s.byMR[br.Name]
		fmt.Fprintf(b, " - [ ] <!-- rebase-branch=%s -->[%s](!%d)%s\n", br.Name, markdown.Line(br.Title), m.IID, armedNote(m))
		armed = armed || m.Automerge
	}
	if armed {
		// The run that merges a request is not the run that writes this
		// issue next: pinup's own merge starts no run, and the dashboard
		// is written again by the next full scan, up to four hours later.
		// Listed as plain "open", a request merged in between read as a
		// claim the dashboard got wrong.
		b.WriteString("\n_Merges automatically when green_: the platform merges it once its pipeline passes, without another run - it may be merged already, and leaves this list on the next run.\n\n")
	}
	b.WriteString(" - [ ] <!-- rebase-all-open-prs -->**Rebase all open merge requests at once**\n\n")
}

// armedNote marks a request the platform will merge on its own once its
// pipeline passes: automerge armed, as the platform reported it when the
// dashboard was written. Short on purpose - one per open request, inside
// the part of the dashboard its size budget never condenses.
func armedNote(m publish.MergeRequest) string {
	if m.Automerge {
		return " — merges automatically when green"
	}
	return ""
}

func (s *sections) actionable(b *strings.Builder) {
	if len(s.planned) == 0 {
		return
	}
	b.WriteString("## Planned\n\nBranches this run planned and could not open here (a dry run, or a limit):\n\n")
	for _, br := range s.planned {
		msg := ""
		if st, ok := s.states[br.Name]; ok {
			msg = " — " + st.Action
			if st.Message != "" {
				msg += ": " + markdown.Line(st.Message)
			}
		}
		fmt.Fprintf(b, " - %s%s\n", markdown.Line(br.Title), msg)
	}
	b.WriteString("\n")
}

// detected lists every dependency by manager and file, with the values the
// plan proposes for it or the reason it proposes none - as much of it as
// the detail asks for.
func (s *sections) detected(b *strings.Builder, detail Detail, full string) {
	plan := s.plan
	b.WriteString("## Detected dependencies\n\n")
	if c := plan.AdvisoryCoverage; c != nil {
		parts := []string{}
		if line := WithdrawalOnlyLine(c.WithdrawalOnly); line != "" {
			parts = append(parts, line)
		}
		if line := NotCoveredLine(c.NotCovered); line != "" {
			parts = append(parts, line)
		}
		if len(parts) > 0 {
			fmt.Fprintf(b, "Advisories were asked for %d of them; %s. No advisory for those means not looked up, not safe.\n\n", c.Asked, strings.Join(parts, "; "))
		}
	}
	if line := ArtifactsLine(plan.Artifacts); line != "" {
		fmt.Fprintf(b, "%s\n\n", line)
	}
	switch detail {
	case DetailNotable:
		fmt.Fprintf(b, "_Condensed to stay within the platform's size limit: components shipped by a build are listed only where there is something to say about one. The full list is in %s._\n\n", fullList(full))
	case DetailCounts:
		fmt.Fprintf(b, "_Condensed to stay within the platform's size limit: managers and files with their counts only. The full list is in %s._\n\n", fullList(full))
	}
	type fileDeps struct {
		manager, file string
		deps          []model.Dependency
	}
	groups := map[string]*fileDeps{}
	var order []string
	for _, d := range plan.Deps {
		k := d.Manager + "\x00" + d.File
		g, ok := groups[k]
		if !ok {
			g = &fileDeps{manager: d.Manager, file: d.File}
			groups[k] = g
			order = append(order, k)
		}
		g.deps = append(g.deps, d)
	}
	sort.Strings(order)
	byManager := map[string][]*fileDeps{}
	var managers []string
	for _, k := range order {
		g := groups[k]
		if _, ok := byManager[g.manager]; !ok {
			managers = append(managers, g.manager)
		}
		byManager[g.manager] = append(byManager[g.manager], g)
	}
	newest := map[string][]string{}
	for _, u := range plan.Updates {
		// One value once: a minor and a major proposed for one dependency
		// are two entries, the same include read from two managers is one.
		if !slices.Contains(newest[u.DepKey], u.NewValue) {
			newest[u.DepKey] = append(newest[u.DepKey], u.NewValue)
		}
	}
	for _, m := range managers {
		files := byManager[m]
		n := 0
		for _, f := range files {
			n += len(f.deps)
		}
		fmt.Fprintf(b, "<details><summary>%s (%d)</summary>\n<blockquote>\n\n", m, n)
		if detail == DetailCounts {
			for _, f := range files {
				fmt.Fprintf(b, " - %s (%d)\n", f.file, len(f.deps))
			}
			b.WriteString("\n</blockquote>\n</details>\n\n")
			continue
		}
		for _, f := range files {
			summary := fmt.Sprintf("%s (%d)", f.file, len(f.deps))
			if m == model.ArtifactManager {
				summary += ", shipped by the build: watched for advisories, not updated on their own"
			}
			fmt.Fprintf(b, "<details><summary>%s</summary>\n\n", summary)
			quiet := 0
			for _, d := range f.deps {
				line, notable := depLine(d, newest[d.Key()])
				if detail == DetailNotable && d.Artifact != nil && !notable {
					quiet++
					continue
				}
				b.WriteString(line + "\n")
			}
			if quiet > 0 {
				fmt.Fprintf(b, " - … and %d more, nothing to say about them\n", quiet)
			}
			b.WriteString("\n</details>\n\n")
		}
		b.WriteString("</blockquote>\n</details>\n\n")
	}
}

// depLine is a dependency's line in the detected list, and whether it says
// more than name and version. A component of an artifact manifest carries
// the same reason on every line - shipped by the build, watched, not
// updated on its own - which its file's summary says once instead: 5892
// copies of it were 0.7 MiB of one dashboard.
func depLine(d model.Dependency, ups []string) (string, bool) {
	value := d.CurrentValue
	if d.CurrentDigest != "" && value != "" {
		value += "@" + short(d.CurrentDigest)
	} else if value == "" {
		value = short(d.CurrentDigest)
	}
	line := fmt.Sprintf(" - `%s %s`", d.DepName, value)
	notable := len(d.Advisories) > 0
	if len(ups) > 0 {
		notable = true
		line += " → [Updates: `" + strings.Join(ups, "`, `") + "`]"
		if d.HeldBack != "" {
			line += " — " + d.HeldBack
		}
	} else if d.SkipReason != "" && !strings.HasPrefix(d.SkipReason, "up to date") && (d.Artifact == nil || d.SkipReason != d.Disabled) {
		notable = true
		line += " — " + d.SkipReason
	}
	// An advisory with its own page - a chart vendor's repository
	// advisory - is linked on its line, fixed or not: no database a
	// reader would look its id up in carries it.
	if linked := model.LinkedAdvisories(d.Advisories); linked != "" {
		notable = true
		line += " — advisories: " + linked
	}
	// A withdrawn current version is said on its line, moved or not.
	if note := d.WithdrawnNote(); note != "" {
		notable = true
		line += " — " + note
	}
	return line, notable
}

func firstBlock(br model.Branch, updates map[string]model.Update) model.Block {
	for _, k := range br.UpdateKeys {
		for _, blk := range updates[k].Blocks {
			if blk.Reason == br.SuppressedBy {
				return blk
			}
		}
	}
	return model.Block{Reason: br.SuppressedBy}
}

func where(w model.Warning) string {
	if w.File != "" {
		return w.File + ": "
	}
	return ""
}

func short(digest string) string {
	if i := strings.Index(digest, ":"); i >= 0 && len(digest) > i+8 {
		return digest[i+1 : i+8]
	}
	if len(digest) > 7 {
		return digest[:7]
	}
	return digest
}

// ArtifactsLine sums the artifact manifests a run read up: "Shipped by the
// build: 523 components from 1 manifest, 519 watched, 4 declared, 23
// skipped (apk 23); 1 manifest could not be read." Empty without manifests.
func ArtifactsLine(reports []model.ArtifactReport) string {
	if len(reports) == 0 {
		return ""
	}
	var components, watched, declared, failed int
	skipped := map[string]int{}
	for _, r := range reports {
		if r.Err != "" {
			failed++
			continue
		}
		components += r.Components
		watched += r.Watched
		declared += r.Declared
		for k, n := range r.Skipped {
			skipped[k] += n
		}
	}
	manifests := "manifests"
	if len(reports) == 1 {
		manifests = "manifest"
	}
	line := fmt.Sprintf("Shipped by the build: %d components from %d %s, %d watched, %d declared", components, len(reports), manifests, watched, declared)
	if len(skipped) > 0 {
		kinds := make([]string, 0, len(skipped))
		total := 0
		for k := range skipped {
			kinds = append(kinds, k)
		}
		sort.Strings(kinds)
		parts := make([]string, 0, len(kinds))
		for _, k := range kinds {
			parts = append(parts, fmt.Sprintf("%s %d", k, skipped[k]))
			total += skipped[k]
		}
		line += fmt.Sprintf(", %d skipped (%s)", total, strings.Join(parts, ", "))
	}
	if failed > 0 {
		noun := "manifests"
		if failed == 1 {
			noun = "manifest"
		}
		line += fmt.Sprintf("; %d %s could not be read", failed, noun)
	}
	return line + "."
}

// NotCoveredLine states the advisory gap: "not covered by advisories: 42
// (docker 30, custom.koh-apk 12)", datasources by count, then by name. ""
// when nothing is uncovered. The dashboard and the advisory watch both say
// it this way.
func NotCoveredLine(byDatasource map[string]int) string {
	return countLine("not covered by advisories", byDatasource)
}

// WithdrawalOnlyLine states what only a withdrawal list speaks for:
// "covered by a withdrawal list only: 68 (custom.koh-apk 68)" - moved off a
// version its publisher withdrew, but asked about at no advisory source.
func WithdrawalOnlyLine(byDatasource map[string]int) string {
	return countLine("covered by a withdrawal list only", byDatasource)
}

// countLine is "<label>: <total> (<datasource> <n>, …)", largest first;
// empty when the total is zero.
func countLine(label string, byDatasource map[string]int) string {
	total := 0
	names := make([]string, 0, len(byDatasource))
	for ds, n := range byDatasource {
		if n > 0 {
			total += n
			names = append(names, ds)
		}
	}
	if total == 0 {
		return ""
	}
	slices.SortFunc(names, func(a, b string) int {
		return cmp.Or(cmp.Compare(byDatasource[b], byDatasource[a]), cmp.Compare(a, b))
	})
	parts := make([]string, len(names))
	for i, ds := range names {
		parts[i] = fmt.Sprintf("%s %d", ds, byDatasource[ds])
	}
	return fmt.Sprintf("%s: %d (%s)", label, total, strings.Join(parts, ", "))
}
