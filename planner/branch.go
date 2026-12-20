// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package planner

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/ohartwig/pinup/hbs"
	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/sched"
	"github.com/ohartwig/pinup/versioning"
)

// The templates that name a branch and title its merge request live in the
// resolved configuration - branchName, branchTopic, commitMessage and their
// per-update-type overrides under digest, pin, group and the rest - and
// were captured by execution with everything else. This file renders them.
// What it adds is measured against the estate's live renovate/* branches
// (testdata/<root>/live/renovate-branches.json): the manager-level commit
// topics Renovate keeps outside the configuration, the "(major)" group
// split, and the cleaning a branch name goes through.

// Builtin digest templates, as captured in config/defaults.json; a
// datasource's own replace them the way ManagerTopic replaces the topic.
const (
	builtinDigestBranchTopic = "{{{depNameSanitized}}}-digest"
	builtinDigestCommitTopic = "{{{depName}}} digest"
	dockerDigestBranchTopic  = "{{{depNameSanitized}}}-{{{currentValue}}}"
	dockerDigestCommitTopic  = "{{{depName}}}{{#if currentValue}}:{{{currentValue}}}{{/if}} Docker digest"
	dockerDigestCommitExtra  = "to {{newDigestShort}}"
	digestConfigKey          = "digest"
)

// withDatasourceDigestDefaults applies the digest templates a datasource
// supplies over the builtin ones. Measured from the estate's open merge
// requests: a docker digest update travels on
// "renovate/registry.ole-hartwig.eu-devops-images-python-3.14" titled
// "update registry.ole-hartwig.eu/devops/images/python:3.14 docker digest to
// 0c9dec5" - the tag in the branch, the tag and the short digest in the
// title - where the builtin templates would say "...-python-digest" and
// "update ... digest to 0c9dec5". A template the configuration changed is
// left alone.
func withDatasourceDigestDefaults(cfg map[string]any, datasource string) map[string]any {
	if datasource != "docker" {
		return cfg
	}
	out := make(map[string]any, len(cfg)+1)
	for k, v := range cfg {
		out[k] = v
	}
	digest := map[string]any{}
	if existing, ok := cfg[digestConfigKey].(map[string]any); ok {
		for k, v := range existing {
			digest[k] = v
		}
	}
	if t, _ := digest["branchTopic"].(string); t == "" || t == builtinDigestBranchTopic {
		digest["branchTopic"] = dockerDigestBranchTopic
	}
	if t, _ := digest["commitMessageTopic"].(string); t == "" || t == builtinDigestCommitTopic {
		digest["commitMessageTopic"] = dockerDigestCommitTopic
	}
	if _, ok := digest["commitMessageExtra"]; !ok {
		digest["commitMessageExtra"] = dockerDigestCommitExtra
	}
	out[digestConfigKey] = digest
	return out
}

// ManagerTopic is the commitMessageTopic a manager supplies when the
// configuration names none. Measured from merge-request titles: "update
// registry.../code-signing docker tag to v1.3.10" for an image, "update
// dependency devops/ci-cd-components/... to v..." for a component include
// read by the same gitlabci manager, "update module
// github.com/aws/aws-sdk-go-v2 to v1.47.0" for gomod.
func ManagerTopic(manager, datasource string) string {
	switch manager {
	case "dockerfile", "gitlabci", "docker-compose", "kustomize", "helm-values":
		if datasource == "docker" {
			return "{{{depName}}} Docker tag"
		}
	case "gomod":
		return "module {{depName}}"
	}
	return ""
}

// updateTypeKey is the configuration object merged over an update of that
// type: config.digest for a digest update, config.major for a major.
func updateTypeKey(t model.UpdateType) string {
	switch t {
	case model.UpdateMajor:
		return "major"
	case model.UpdateMinor:
		return "minor"
	case model.UpdatePatch:
		return "patch"
	case model.UpdateDigest:
		return "digest"
	case model.UpdatePin:
		return "pin"
	case model.UpdatePinDigest:
		return "pinDigest"
	case model.UpdateRollback:
		return "rollback"
	case model.UpdateReplacement:
		return "replacement"
	case model.UpdateLockFileMaintenance:
		return "lockFileMaintenance"
	}
	return ""
}

// Named is one update with its branch name and messages rendered.
type Named struct {
	Update model.Update
	Branch string
	// Prefix is the configured branchPrefix, what Slug is Branch without.
	Prefix string
	// Title is the message for this update on its own. GroupTitle is the
	// message when it shares a branch with others, taking the extra ("to
	// v4") the members agree on, or none.
	Title      string
	GroupTitle func(extra string) string
	// Extra is the rendered commitMessageExtra of this update, for the
	// group to compare.
	Extra string
	// CommitBody is the rendered commitBody, what goes under the title of
	// the commit. Empty when the configuration sets none.
	CommitBody string
	GroupName  string
	GroupSlug  string
	Automerge  bool
	// AutomergeDirect mirrors model.Branch.AutomergeDirect: nil is the
	// default (on), and it only ever matters where Automerge is set.
	AutomergeDirect *bool
	Labels          []string
	// Notes are the rendered prBodyNotes: what a person wrote next to the
	// rule for whoever reads the merge request.
	Notes    []string
	Schedule []string
	Timezone string
	// AutomergeSchedule is the rendered configuration's automergeSchedule.
	AutomergeSchedule []string
	// MergeSchedule is the window an automerge of this update waits for
	// (MergeSchedule, the function); the caller sets it, since only the
	// caller knows whether automergeSchedule was configured at all. Empty
	// means the merge waits for no window.
	MergeSchedule []string
	// MergeDelay is the wait after the request opens before an automerge
	// of this update may happen (model.Branch.MergeDelay); the caller
	// sets it. Empty means none.
	MergeDelay string
}

// Name renders the branch name and commit message for one update from the
// configuration the rules produced for it. vs is used to read the new
// version's components for the template variables.
func Name(u model.Update, cfg map[string]any, vs versioning.Registry) (Named, error) {
	cfg = withDatasourceDigestDefaults(cfg, u.Dep.Datasource)
	cfg = overlay(cfg, updateTypeKey(u.Type.Renovate()))

	// The configuration before the group overlay names a single update;
	// measured, a group of one is titled like the update itself -
	// "renovate/major-typo3-core" carries "update dependency typo3/cms-core
	// to v14", not "update TYPO3 Core (major)".
	single := cfg
	groupName, _ := cfg["groupName"].(string)
	groupSlug, _ := cfg["groupSlug"].(string)
	grouped := groupName != ""
	majorGroup := false
	if grouped {
		cfg = overlay(cfg, "group")
		if groupSlug == "" {
			groupSlug = Slugify(groupName)
		}
		// A group's majors travel on their own branch. Measured:
		// "renovate/major-hocuspocus-packages", "renovate/major-laravel".
		if sep, _ := cfg["separateMajorMinor"].(bool); sep && u.Type.Renovate() == model.UpdateMajor {
			majorGroup = true
			groupSlug = "major-" + groupSlug
		}
	}

	env := variables(u, cfg, vs, groupName, groupSlug)
	render := func(c map[string]any, key string) (string, error) {
		tmpl, _ := c[key].(string)
		if tmpl == "" {
			return "", nil
		}
		out, _, err := hbs.RenderString(tmpl, env)
		if err != nil {
			return "", fmt.Errorf("%s: %w", key, err)
		}
		return out, nil
	}

	topic, err := render(cfg, "branchTopic")
	if err != nil {
		return Named{}, err
	}
	env.Values["branchTopic"] = topic
	branch, err := render(cfg, "branchName")
	if err != nil {
		return Named{}, err
	}
	branch = cleanBranchName(branch)

	// A manager's own commit topic sits between Renovate's default and
	// anything the configuration set: it applies when the topic is still
	// the builtin default.
	if topic, _ := single["commitMessageTopic"].(string); topic == "" || topic == builtinTopic {
		if mt := ManagerTopic(u.Dep.Manager, u.Dep.Datasource); mt != "" {
			single = overlay(single, "")
			single["commitMessageTopic"] = mt
		}
	}
	prefix := semanticPrefix(cfg)
	lower := true
	if lc, _ := cfg["commitMessageLowerCase"].(string); lc == "never" {
		lower = false
	}
	message := func(c map[string]any, extra *string) (string, error) {
		for _, part := range []string{"commitMessageAction", "commitMessageTopic", "commitMessageExtra", "commitMessageSuffix"} {
			v, err := render(c, part)
			if err != nil {
				return "", err
			}
			env.Values[part] = strings.TrimSpace(v)
		}
		if extra != nil {
			env.Values["commitMessageExtra"] = *extra
		}
		env.Values["commitMessagePrefix"] = prefix
		msg, err := render(c, "commitMessage")
		if err != nil {
			return "", err
		}
		msg = strings.Join(strings.Fields(msg), " ")
		if prefix != "" && lower {
			msg = lowerAfterPrefix(msg, prefix)
		}
		return msg, nil
	}
	title, err := message(single, nil)
	if err != nil {
		return Named{}, err
	}
	extra := env.Values["commitMessageExtra"]
	body, err := render(single, "commitBody")
	if err != nil {
		return Named{}, err
	}

	branchPrefix, _ := cfg["branchPrefix"].(string)
	n := Named{Update: u, Branch: branch, Prefix: branchPrefix, Title: title, Extra: extra, CommitBody: strings.TrimSpace(body), GroupSlug: groupSlug}
	if grouped {
		n.GroupName = groupName
		n.GroupTitle = func(extra string) string {
			// Measured: "update hocuspocus packages to v4" when the
			// members agree on the version, "update laravel (major)" when
			// they do not. The suffix marks a major group that cannot
			// name one target.
			c := cfg
			if majorGroup && extra == "" {
				c = overlay(cfg, "")
				c["groupName"] = groupName + " (major)"
				env.Values["groupName"] = groupName + " (major)"
				defer func() { env.Values["groupName"] = groupName }()
			}
			t, err := message(c, &extra)
			if err != nil {
				return title
			}
			return t
		}
	}
	n.Automerge, _ = cfg["automerge"].(bool)
	// Absent means on: the alternative is a request pinup reported as
	// automerging that then waits for the next run, which is the defect
	// this exists to close. `automergeDirect: false` restores the wait.
	if v, ok := cfg["automergeDirect"].(bool); ok {
		n.AutomergeDirect = &v
	}
	n.Labels = append(stringsOf(cfg["labels"]), stringsOf(cfg["addLabels"])...)
	for _, note := range stringsOf(cfg["prBodyNotes"]) {
		out, _, err := hbs.RenderString(note, env)
		if err != nil {
			return Named{}, fmt.Errorf("prBodyNotes: %w", err)
		}
		if out = strings.TrimSpace(out); out != "" {
			n.Notes = append(n.Notes, out)
		}
	}
	n.Schedule = stringsOf(cfg["schedule"])
	n.Timezone, _ = cfg["timezone"].(string)
	n.AutomergeSchedule = stringsOf(cfg["automergeSchedule"])
	return n, nil
}

// MergeSchedule is the window an automerge of n waits for.
//
// An automergeSchedule the configuration sets decides - "at any time"
// included, which lets a rule whose schedule only paces creation (an
// hourly throttle) keep merging around the clock. Renovate gates the
// merge on automergeSchedule alone, whose default is "at any time"; pinup
// falls back to the schedule while nothing set automergeSchedule, so a
// rule that keeps a restart into the night with `schedule` alone keeps
// the merge there as well. explicit says whether anything but the builtin
// defaults set automergeSchedule for the update.
//
// A security fix merges at any time: vulnerabilityAlerts lifts its
// schedule, and a window on the merge would hold the one update that
// should not wait.
func MergeSchedule(n Named, explicit bool) []string {
	switch {
	case n.Update.SecurityFix:
		return nil
	case explicit:
		if narrows(n.AutomergeSchedule) {
			return n.AutomergeSchedule
		}
		return nil
	case narrows(n.Schedule):
		return n.Schedule
	}
	return nil
}

// narrows reports whether a schedule closes at any time: a list that is
// empty or carries an "at any time" is open always (sched.Parse).
func narrows(exprs []string) bool {
	if len(exprs) == 0 {
		return false
	}
	for _, e := range exprs {
		if sched.IsAnyTime(strings.TrimSpace(e)) {
			return false
		}
	}
	return true
}

// JudgeMergeWindow records on the plan whether the branch's merge window is
// open at now and when it next opens. The runner and the arm watch judge it
// again when they merge; this is what the plan reader sees.
func JudgeMergeWindow(b *model.Branch, now time.Time) error {
	if len(b.MergeWindow.Raw) == 0 {
		return nil
	}
	s, err := sched.Parse(b.MergeWindow.Raw, b.MergeWindow.Timezone)
	if err != nil {
		return err
	}
	b.MergeWindow.Active = s.IsActive(now)
	b.MergeWindow.NextOpen = time.Time{}
	if !b.MergeWindow.Active {
		b.MergeWindow.NextOpen = s.NextOpen(now).UTC()
	}
	return nil
}

// LongerDelay reports whether the wait a is longer than b, both in
// minimumReleaseAge's form. A wait that does not parse counts as longer
// than any: it reaches the runner, which withholds the merge and says why,
// rather than vanishing behind a shorter one.
func LongerDelay(a, b string) bool {
	if a == "" {
		return false
	}
	da, errA := ParseAge(a)
	if errA != nil {
		return true
	}
	db, errB := ParseAge(b)
	return errB == nil && da > db
}

// mergeWindowOf compiles a member's merge window for the branch.
func mergeWindowOf(n Named) (model.Window, error) {
	if len(n.MergeSchedule) == 0 {
		return model.Window{}, nil
	}
	s, err := sched.Parse(n.MergeSchedule, n.Timezone)
	if err != nil {
		return model.Window{}, err
	}
	return model.Window{Expr: s.String(), Kind: sched.Kind(n.MergeSchedule[0]), Timezone: s.Timezone(), Active: true, Raw: slices.Clone(n.MergeSchedule)}, nil
}

// Compose turns named updates into branches: one per branch name, with the
// updates that share it. A branch all of whose updates are held is kept,
// marked SuppressedBy and without edits - the shadow comparator needs to
// see what pinup would have pushed and why it did not - while a branch
// with at least one actionable update carries only those. A branch of one
// is titled as its update; a group is titled as the group, with the extra
// its members agree on.
// branchLevelBlock returns the block that holds a whole branch, when the
// update carries one: a schedule window or a dashboard approval.
func branchLevelBlock(u model.Update) (model.Block, bool) {
	for _, b := range u.Blocks {
		if b.Reason == model.BlockSchedule || b.Reason == model.BlockDashboardApproval {
			return b, true
		}
	}
	return model.Block{}, false
}

// carriesSecurityFix reports whether an actionable member of a branch is
// planned as a security fix - a version bump or a lock refresh.
func carriesSecurityFix(members []Named) bool {
	for _, n := range members {
		if n.Update.SecurityFix && !n.Update.Blocked() {
			return true
		}
	}
	return false
}

// securityLead is the first actionable security fix among a branch's
// members, the one the branch is titled after.
func securityLead(members []Named) (Named, bool) {
	for _, n := range members {
		if u := n.Update; u.SecurityFix && !u.Blocked() {
			return n, true
		}
	}
	return Named{}, false
}

// securityByLifts reports whether every actionable security fix of a branch
// claims its fix through the lock alone - a lock refresh, or a bump that
// moves a transitive package - so that reading the lock back decides it.
func securityByLifts(members []Named) bool {
	for _, n := range members {
		u := n.Update
		if u.SecurityFix && !u.Blocked() && u.Type != model.UpdateLockFileMaintenance && len(u.TransitiveFixes) == 0 {
			return false
		}
	}
	return true
}

// oneUpdatePerDependency keeps one actionable update per dependency and
// branch: the highest bucket, a major before a minor before a patch. The
// planner offers a major and a minor-or-patch bucket for one dependency,
// and with separateMajorMinor off both name the same branch; written
// together, they are two edits of one value, which apply refuses, so
// neither was written. Renovate offers the newest version alone there.
// Measured 2026-10-31: devops/images/reuse, k6, pinup, pki and trufflehog
// held their Tumbleweed snapshot pin four days ("editRefused ... the
// ranges overlap") because a later revision of the pinned day and a later
// day were both newer, and the snapshot rule sets separateMajorMinor off.
// A held update is left alone: it carries no edit onto an actionable
// branch, and a held branch carries none at all.
func oneUpdatePerDependency(named []Named) []Named {
	rank := func(t model.UpdateType) int {
		switch t {
		case model.UpdateMajor:
			return 3
		case model.UpdateMinor:
			return 2
		case model.UpdatePatch:
			return 1
		}
		return 0
	}
	best := map[string]int{}
	for i, n := range named {
		if n.Update.Blocked() || rank(n.Update.Type) == 0 {
			continue
		}
		k := n.Branch + "\x00" + n.Update.DepKey
		if j, ok := best[k]; !ok || rank(n.Update.Type) > rank(named[j].Update.Type) {
			best[k] = i
		}
	}
	out := named[:0:0]
	for i, n := range named {
		if !n.Update.Blocked() && rank(n.Update.Type) > 0 {
			if best[n.Branch+"\x00"+n.Update.DepKey] != i {
				continue
			}
		}
		out = append(out, n)
	}
	return out
}

func Compose(named []Named) ([]model.Branch, error) {
	type member struct {
		branch  *model.Branch
		members []Named
	}
	byName := map[string]*member{}
	var order []string
	// Actionable updates first, so a branch with any of them is built from
	// those; held ones only add a branch when nothing actionable shares it.
	ordered := append([]Named(nil), named...)
	sort.SliceStable(ordered, func(i, j int) bool { return !ordered[i].Update.Blocked() && ordered[j].Update.Blocked() })
	ordered = oneUpdatePerDependency(ordered)
	for _, n := range ordered {
		m, ok := byName[n.Branch]
		if ok && n.Update.Blocked() {
			// A security fix on the branch is not held by a sibling's
			// window: the lock-file-maintenance branch carries every
			// lock's refresh, and a composer.lock outside its window held
			// the package-lock.json refresh that fixed an advisory with it
			// (ai-ready-platform/platform/commerce, source-map-js 1.2.1,
			// 2026-10-07); a group does the same to a version bump - on
			// devops/images/golang the Go 1.27.4 security fix shares the
			// snapshots branch with the Tumbleweed pin, whose external
			// throttle held the fix until the next of the hours
			// 0/4/8/12/16/20 (2026-11-12). The sibling stays off the
			// branch until its own window, as a release age would keep it,
			// and joins the open request in that window. An approval still
			// holds the branch: that is a decision, not timing.
			if blk, level := branchLevelBlock(n.Update); level && blk.Reason == model.BlockSchedule && carriesSecurityFix(m.members) {
				continue
			}
			if m.branch.SuppressedBy == "" {
				if blk, level := branchLevelBlock(n.Update); level {
					// A schedule or a dashboard approval is decided for
					// the branch, not the member: Renovate holds a whole
					// pin group behind the window one of its images falls
					// under (measured on devops/ci-cd-components/
					// composed-default-pipelines, "pin dependencies" of
					// four images awaiting the throttle two of them
					// carry). The members already on the branch are held
					// with it; a release age or a missing toolchain, by
					// contrast, is the member's own, and that member stays
					// off an actionable branch.
					m.branch.SuppressedBy = blk.Reason
					m.branch.HeldWith = blk
					if len(n.Schedule) > 0 && blk.Reason == model.BlockSchedule {
						if s, err := sched.Parse(n.Schedule, n.Timezone); err == nil {
							m.branch.Schedule = model.Window{Expr: s.String(), Kind: sched.Kind(n.Schedule[0]), Timezone: s.Timezone(), Active: false, NextOpen: blk.Until}
						}
					}
				} else {
					continue // an actionable branch; the held update stays off it
				}
			}
		}
		if !ok {
			b := &model.Branch{
				Name: n.Branch, Slug: strings.TrimPrefix(n.Branch, n.Prefix),
				GroupName: n.GroupName, Automerge: n.Automerge,
				AutomergeDirect: n.AutomergeDirect, Labels: n.Labels,
				CommitBody: n.CommitBody,
			}
			if n.Update.Blocked() {
				b.SuppressedBy = n.Update.SuppressedBy
				if b.SuppressedBy == "" {
					b.SuppressedBy = n.Update.Blocks[0].Reason
				}
			}
			if len(n.Schedule) > 0 {
				s, err := sched.Parse(n.Schedule, n.Timezone)
				if err != nil {
					return nil, err
				}
				b.Schedule = model.Window{Expr: s.String(), Kind: sched.Kind(n.Schedule[0]), Timezone: s.Timezone(), Active: true}
				// The decision was made per update, against the plan's
				// clock; the window reports it rather than deciding again.
				for _, blk := range n.Update.Blocks {
					if blk.Reason == model.BlockSchedule {
						b.Schedule.Active, b.Schedule.NextOpen = false, blk.Until
					}
				}
			}
			m = &member{branch: b}
			byName[n.Branch] = m
			order = append(order, n.Branch)
		}
		m.branch.UpdateKeys = append(m.branch.UpdateKeys, n.Update.Key())
		// A group merges automatically only if every member may, and it
		// merges directly only if no member forbids that.
		m.branch.Automerge = m.branch.Automerge && n.Automerge
		// The branch merges inside the window of the first member that has
		// one: members of a branch come from one rule set, and a window
		// one of them brings holds the whole merge, as a schedule holds the
		// whole branch.
		if len(m.branch.MergeWindow.Raw) == 0 {
			w, err := mergeWindowOf(n)
			if err != nil {
				return nil, err
			}
			m.branch.MergeWindow = w
		}
		// The longest wait a member brings holds the whole merge.
		if LongerDelay(n.MergeDelay, m.branch.MergeDelay) {
			m.branch.MergeDelay = n.MergeDelay
		}
		if n.AutomergeDirect != nil && !*n.AutomergeDirect {
			off := false
			m.branch.AutomergeDirect = &off
		}
		// A note is said once, whichever members carry it.
		for _, note := range n.Notes {
			if !strings.Contains(m.branch.Body, note) {
				if m.branch.Body != "" {
					m.branch.Body += "\n\n"
				}
				m.branch.Body += note
			}
		}
		m.members = append(m.members, n)
	}
	out := make([]model.Branch, 0, len(order))
	for _, name := range order {
		m := byName[name]
		// A branch that carries a security fix is titled and labelled by
		// it, whichever member came first: a group's members share one
		// configuration but for what vulnerabilityAlerts lays over the fix
		// - the [security] suffix, the security label. Until 2026-11-12 the
		// branch took both from its first member alone.
		first := m.members[0]
		if lead, ok := securityLead(m.members); ok {
			first = lead
			labels := slices.Clone(m.branch.Labels)
			for _, l := range lead.Labels {
				if !slices.Contains(labels, l) {
					labels = append(labels, l)
				}
			}
			m.branch.Labels = labels
			m.branch.SecurityByLifts = securityByLifts(m.members)
		}
		// Measured: "renovate/ci-components" on moselwal-websites-deploy is
		// titled "update dependency devops/ci-cd-components/deploy-tools
		// to ..." - one dependency, read by two managers, is one update
		// for the title's purposes.
		distinct := map[string]bool{}
		for _, n := range m.members {
			distinct[n.Update.Dep.DepName+"\x00"+n.Update.NewValue] = true
		}
		switch {
		case len(distinct) == 1 || first.GroupTitle == nil:
			m.branch.Title = first.Title
		default:
			shared := first.Extra
			for _, n := range m.members {
				if n.Extra != shared {
					shared = ""
					break
				}
			}
			m.branch.Title = first.GroupTitle(shared)
		}
		m.branch.Title = ciCommitType(m.branch.Title, m.members)
		// A security fix merges at any time (MergeSchedule), and so does
		// the branch that carries one: the window a sibling brings would
		// hold the fix's merge as its schedule held the fix's creation.
		if !m.branch.Automerge || carriesSecurityFix(m.members) {
			m.branch.MergeWindow = model.Window{}
		}
		// A wait before the merge is a wait before an automerge; a branch
		// that does not automerge has none to report.
		if !m.branch.Automerge {
			m.branch.MergeDelay = ""
		}
		out = append(out, *m.branch)
	}
	return out, nil
}

// ciCommitType retypes a branch that touches pipeline files alone - every
// member's file is .gitlab-ci.yml or under .gitlab/, and every member is
// the pipeline's own: an image a job runs in, a component it includes,
// found by the pipeline manager - from chore to ci. A bump there is
// tooling, whatever it bumps: the build is the same, the image identical;
// released as a chore it makes a new tag for the same bytes, which every
// consumer then rolls out for nothing (measured: devops/images/c2patool
// 2.1.10 and 2.1.11, one digest, the difference a container-scanning
// analyzer pin in .gitlab-ci.yml). `ci` is no release type in the estate's
// rule set; a pin in a Containerfile stays chore and releases. So does a
// pin the pipeline file carries for the product - a version variable
// under a `# renovate:` annotation, found by a custom manager: measured
// 2026-09-14, devops/images/pinup's PINUP_VERSION retyped to ci went
// unreleased, and the image stayed on the old binary. Only the default
// chore is retyped - a fix, or a type a rule set, stands. Decided
// 2026-09-14; Renovate gets no rule for it, yasrt and pinup carry it.
func ciCommitType(title string, members []Named) string {
	if len(members) == 0 {
		return title
	}
	// What the pipeline manager found is the pipeline's own; a custom
	// manager's find is too when the pipeline manager found the same
	// dependency in the same file (the estate's regex manager 15 reads
	// component includes beside gitlabci, and both land on the branch).
	// A custom manager's find nobody else made - an annotated variable -
	// is the product's.
	own := map[string]bool{}
	for _, n := range members {
		if d := n.Update.Dep; d.CustomManager == model.NoCustomManager && isPipelineManager(d.Manager) {
			own[d.File+"\x00"+d.DepName] = true
		}
	}
	for _, n := range members {
		d := n.Update.Dep
		if !IsPipelineFile(d.File) || !own[d.File+"\x00"+d.DepName] {
			return title
		}
	}
	switch {
	case strings.HasPrefix(title, "chore(deps):"), strings.HasPrefix(title, "chore:"):
		return "ci" + strings.TrimPrefix(title, "chore")
	}
	return title
}

// isPipelineManager names the managers that read a pipeline file for the
// pipeline's own needs: the images its jobs run in, the components and
// actions it includes.
func isPipelineManager(manager string) bool {
	switch manager {
	case "gitlabci", "gitlabci-include", "github-actions", "woodpecker", "drone", "azure-pipelines", "bitbucket-pipelines", "travis", "circleci", "buildkite", "jenkins":
		return true
	}
	return false
}

// CommitTypeFor is the runner's second look, with the files a branch
// actually commits, tasks included: a ci title over a set that reaches
// outside the pipeline is a chore after all, and releases. The other
// direction is ciCommitType's alone - it knows the managers, the paths do
// not say which pin is the product's.
func CommitTypeFor(title string, files []string) string {
	if len(files) == 0 {
		return title
	}
	for _, f := range files {
		if IsPipelineFile(f) {
			continue
		}
		switch {
		case strings.HasPrefix(title, "ci(deps):"), strings.HasPrefix(title, "ci:"):
			return "chore" + strings.TrimPrefix(title, "ci")
		}
		return title
	}
	return title
}

// IsPipelineFile reports whether a path is a CI definition: the file or
// directory each platform reserves for its pipelines, at any depth. What
// a build produces - a Containerfile, a compose file, a component's own
// templates, a chart - is not on the list: that is the product.
func IsPipelineFile(path string) bool {
	base := path[strings.LastIndex(path, "/")+1:]
	switch base {
	case ".gitlab-ci.yml", ".gitlab-ci.yaml", // GitLab
		".woodpecker.yml", ".woodpecker.yaml", // Woodpecker
		".drone.yml", ".drone.yaml", // Drone
		"azure-pipelines.yml", "azure-pipelines.yaml", // Azure Pipelines
		"bitbucket-pipelines.yml", // Bitbucket
		".travis.yml",             // Travis
		"Jenkinsfile":             // Jenkins
		return true
	}
	for _, dir := range []string{
		".gitlab/",                                 // GitLab: included pipeline files
		".github/workflows/",                       // GitHub Actions
		".github/actions/",                         // GitHub Actions: local actions
		".forgejo/workflows/", ".gitea/workflows/", // Forgejo, Gitea
		".woodpecker/", ".circleci/", ".buildkite/", ".azure-pipelines/",
	} {
		if strings.HasPrefix(path, dir) || strings.Contains(path, "/"+dir) {
			return true
		}
	}
	return false
}

// Overlay merges the configuration object for an update type - config.digest
// for a digest update, config.lockFileMaintenance for a lock refresh - over
// a copy of cfg, the way Renovate applies per-update-type settings. The
// policy and the branch naming both read the result.
func Overlay(cfg map[string]any, t model.UpdateType) map[string]any {
	return overlay(cfg, updateTypeKey(t.Renovate()))
}

// UpdateTypeKey names the configuration object Overlay merges for an update
// of type t: "digest" for a digest update, "major" for a major.
func UpdateTypeKey(t model.UpdateType) string {
	return updateTypeKey(t.Renovate())
}

// OverlayKey merges the named configuration object over a copy of cfg -
// "vulnerabilityAlerts" over a security fix, after the rules and the
// update type's own object, which is the order Renovate forces it in.
func OverlayKey(cfg map[string]any, key string) map[string]any {
	return overlay(cfg, key)
}

// overlay merges cfg[key], when it is an object, over a copy of cfg -
// Renovate's per-update-type and group configuration. Objects merge one
// level deep; that is as deep as these objects go.
func overlay(cfg map[string]any, key string) map[string]any {
	out := make(map[string]any, len(cfg))
	for k, v := range cfg {
		out[k] = v
	}
	if key == "" {
		return out
	}
	obj, ok := cfg[key].(map[string]any)
	if !ok {
		return out
	}
	for k, v := range obj {
		if sub, ok := v.(map[string]any); ok {
			if existing, ok := out[k].(map[string]any); ok {
				merged := make(map[string]any, len(existing)+len(sub))
				for kk, vv := range existing {
					merged[kk] = vv
				}
				for kk, vv := range sub {
					merged[kk] = vv
				}
				out[k] = merged
				continue
			}
		}
		out[k] = v
	}
	return out
}

func variables(u model.Update, cfg map[string]any, vs versioning.Registry, groupName, groupSlug string) hbs.MapEnv {
	env := hbs.MapEnv{Values: map[string]string{}, Absent: map[string]bool{}}
	set := func(k, v string) {
		if v == "" {
			env.Absent[k] = true
			return
		}
		env.Values[k] = v
	}
	d := u.Dep
	set("depName", d.DepName)
	set("updateType", u.Type.Renovate().String())
	set("packageName", d.PackageName)
	set("depNameSanitized", sanitizeDepName(d.DepName))
	set("datasource", d.Datasource)
	set("manager", d.Manager)
	set("currentValue", d.CurrentValue)
	set("currentDigest", d.CurrentDigest)
	set("newValue", u.NewValue)
	set("newVersion", u.NewVersion)
	set("newDigest", u.NewDigest)
	if len(u.NewDigest) > 7 {
		short := u.NewDigest
		if i := strings.IndexByte(short, ':'); i >= 0 {
			short = short[i+1:]
		}
		set("newDigestShort", short[:7])
	}
	set("groupName", groupName)
	set("groupSlug", groupSlug)
	for k, v := range map[string]any{
		"branchPrefix": cfg["branchPrefix"], "additionalBranchPrefix": cfg["additionalBranchPrefix"],
		"separateMinorPatch": cfg["separateMinorPatch"], "separateMultipleMinor": cfg["separateMultipleMinor"],
		"commitMessageSuffix": cfg["commitMessageSuffix"],
	} {
		switch x := v.(type) {
		case string:
			set(k, x)
		case bool:
			if x {
				set(k, "true")
			}
		}
	}
	flags := map[string]bool{
		"isMajor": u.Type.Renovate() == model.UpdateMajor, "isMinor": u.Type == model.UpdateMinor, "isPatch": u.Type == model.UpdatePatch,
		"isDigest": u.Type == model.UpdateDigest, "isPin": u.Type == model.UpdatePin, "isPinDigest": u.Type == model.UpdatePinDigest,
		"isLockfileUpdate": u.Type == model.UpdateLockFileMaintenance, "isReplacement": u.Type == model.UpdateReplacement,
	}
	// isSingleVersion is whether the new value is one version rather than
	// a range - "3.11.3", not "^8.5.10".
	scheme, schemeErr := vs.Get(firstNonEmpty(d.Versioning, "semver"))
	if schemeErr == nil && u.NewValue != "" && scheme.IsVersion(u.NewValue) {
		flags["isSingleVersion"] = true
	}
	for k, v := range flags {
		if v {
			set(k, "true")
		}
	}
	if schemeErr == nil && u.NewVersion != "" {
		if maj, ok := scheme.Major(u.NewVersion); ok {
			set("newMajor", strconv.Itoa(maj))
			set("prettyNewMajor", "v"+strconv.Itoa(maj))
		}
		if min, ok := scheme.Minor(u.NewVersion); ok {
			set("newMinor", strconv.Itoa(min))
		}
	}
	if u.NewVersion != "" {
		pretty := u.NewVersion
		if !strings.HasPrefix(pretty, "v") && pretty != "" && unicode.IsDigit(rune(pretty[0])) {
			pretty = "v" + pretty
		}
		set("prettyNewVersion", pretty)
	}
	return env
}

// sanitizeDepName is Renovate's depNameSanitized, measured on the estate:
// "golang.org/x/mobile" -> "golang.org-x-mobile", "@scope/pkg" ->
// "scope-pkg", "https://github.com/crowdsecurity/hub" ->
// "https-github.com-crowdsecurity-hub".
func sanitizeDepName(name string) string {
	s := strings.ReplaceAll(name, "@", "")
	s = strings.ReplaceAll(s, "://", "-")
	s = strings.ReplaceAll(s, "/", "-")
	s = strings.ReplaceAll(s, ":", "-")
	return s
}

var branchUnsafe = regexp.MustCompile(`[^A-Za-z0-9/._-]+`)

// cleanBranchName is what a rendered name goes through before git sees it:
// runs of characters git refuses or that read badly become one dash, and a
// dash never leads or trails a path segment.
func cleanBranchName(s string) string {
	s = branchUnsafe.ReplaceAllString(s, "-")
	parts := strings.Split(s, "/")
	for i := range parts {
		parts[i] = strings.Trim(parts[i], "-.")
	}
	return strings.Join(parts, "/")
}

// Slugify is the slug of a group name: lowercase, runs of anything but
// letters and digits become one dash. "Pin Dependencies" ->
// "pin-dependencies", "hocuspocus packages" -> "hocuspocus-packages".
func Slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			dash = false
			continue
		}
		if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}

// semanticPrefix is "chore(deps):" - the configured type and scope - when
// semantic commits are on or auto, else the configured prefix.
func semanticPrefix(cfg map[string]any) string {
	if p, ok := cfg["commitMessagePrefix"].(string); ok && p != "" {
		return p
	}
	mode, _ := cfg["semanticCommits"].(string)
	if mode == "disabled" {
		return ""
	}
	typ, _ := cfg["semanticCommitType"].(string)
	if typ == "" {
		typ = "chore"
	}
	scope, _ := cfg["semanticCommitScope"].(string)
	if scope != "" {
		return typ + "(" + scope + "):"
	}
	return typ + ":"
}

// lowerAfterPrefix lowercases everything after the semantic prefix.
// Measured: "update ci components" from groupName "CI components", and
// "[security]" from the "[SECURITY]" suffix.
func lowerAfterPrefix(msg, prefix string) string {
	rest := strings.TrimLeft(strings.TrimPrefix(msg, prefix), " ")
	if rest == "" {
		return msg
	}
	return prefix + " " + strings.ToLower(rest)
}

// builtinTopic is Renovate's default commitMessageTopic, the one a
// manager's own topic replaces.
const builtinTopic = "dependency {{depName}}"

func stringsOf(v any) []string {
	list, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, e := range list {
		if s, ok := e.(string); ok {
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}
