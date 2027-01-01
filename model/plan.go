// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package model

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"time"
)

// Edit is a byte-range replacement in one file. Apply consumes these and
// nothing else, which is what keeps text managers format-preserving: the bytes
// outside the range are copied through untouched, so comments, key order and
// line endings survive.
type Edit struct {
	File         string `json:"file"`
	Start        int    `json:"start"`
	End          int    `json:"end"`
	Old          string `json:"old"`
	New          string `json:"new"`
	Manager      string `json:"manager"`
	SHA256Before string `json:"sha256Before,omitempty"`
	SHA256After  string `json:"sha256After,omitempty"`
}

// Overlaps reports whether two edits touch the same bytes of the same file.
// Two managers matching one value is a real case - composer.json is matched by
// both the composer manager and a custom manager - and the applier must report
// it rather than write twice.
func (e Edit) Overlaps(o Edit) bool {
	return e.File == o.File && e.Start < o.End && o.Start < e.End
}

// ExecutionMode is how often a post-upgrade task runs.
type ExecutionMode string

const (
	// ExecUpdate runs the command once per update, scoped by FileFilters.
	ExecUpdate ExecutionMode = "update"
	// ExecBranch runs it once per branch, after all edits are applied.
	ExecBranch ExecutionMode = "branch"
)

// Task is a post-upgrade command, already expanded and already matched against
// the allowlist. It is never handed to a shell.
type Task struct {
	// Kind is "lock-refresh" for the toolchain run pinup itself asks for
	// when a manifest with a lock file changes, or "post-upgrade" for a
	// command the configuration's postUpgradeTasks names.
	Kind string `json:"kind"`
	// Manager is the manager whose files the task works on.
	Manager string `json:"manager,omitempty"`
	// Dir is the directory the command runs in, relative to the checkout.
	Dir string `json:"dir,omitempty"`
	// Command is the argv, split. There is no shell, so no quoting rules and
	// no injection surface.
	Command       []string      `json:"command"`
	ExecutionMode ExecutionMode `json:"executionMode"`
	FileFilters   []string      `json:"fileFilters,omitempty"`
	// DropWhenUnchanged is postUpgradeTasks' dropWhenUnchanged: when every
	// such task of a branch ran, none of them changed a file, and a file
	// within their fileFilters exists in the tree, the branch is not
	// written - its edits alone are not worth a merge request. A pin
	// bumped in every image when only a few images' package locks move
	// is the case it was made for (koh-lock, 2026-11).
	DropWhenUnchanged bool `json:"dropWhenUnchanged,omitzero"`
	// AllowedBy is the index of the allowlist pattern that admitted this
	// command, or -1 for a lock refresh pinup composed itself. A command
	// that ran because the allowlist was too loose is then visibly
	// different from one that matched the intended entry.
	AllowedBy int    `json:"allowedBy"`
	Origin    Origin `json:"origin"`
	// Lifts are the locked packages the task is run to move off a
	// vulnerable version - a security lock refresh. The runner reads the
	// lock back after the task and says which of them did not move: a
	// merge request titled [security] that left the advisory in place is
	// how fast-uri 3.1.8 stayed in ten repositories for four days
	// (2026-10-20..24) while every refresh merged.
	Lifts []Lift `json:"lifts,omitempty"`
	// PruneLock names the packages whose entries the runner removes from
	// the npm lock (package-lock.json, npm-shrinkwrap.json) in Dir before
	// the command runs, so that npm resolves them afresh from the manifest
	// the branch edited. See plugin.LockRefresh for why.
	PruneLock []string `json:"pruneLock,omitempty"`
}

// Lift is one locked package a security lock refresh must move: the name,
// the vulnerable version the lock pinned, and the first fixed version.
type Lift struct {
	Package   string `json:"package"`
	Installed string `json:"installed"`
	Fixed     string `json:"fixed,omitempty"`
}

// Task kinds.
const (
	TaskLockRefresh = "lock-refresh"
	TaskPostUpgrade = "post-upgrade"
)

// Window is a resolved schedule window, rendered into the plan so a reader can
// see when a held branch thaws.
type Window struct {
	Expr     string    `json:"expr"`
	Kind     string    `json:"kind"` // "natural" or "cron"
	Timezone string    `json:"timezone,omitempty"`
	Active   bool      `json:"active"`
	NextOpen time.Time `json:"nextOpen,omitzero"`
	// Raw is the expression list as configured, for a window that is
	// judged again after the plan - the merge window is evaluated at the
	// moment of merging, not only when the plan was made. Empty for the
	// branch's creation window, which the plan decides once.
	Raw []string `json:"raw,omitempty"`
}

// ExistingBranch describes a branch already on the platform, so the plan can
// say it is being adopted rather than created. Branch naming compatibility is
// what makes adoption possible at cutover.
type ExistingBranch struct {
	Name    string `json:"name"`
	SHA     string `json:"sha"`
	MRIID   int    `json:"mrIid,omitempty"`
	MRState string `json:"mrState,omitempty"`
}

// Branch is one merge request's worth of work.
type Branch struct {
	Name string `json:"name"`
	// PlannedName is what the branch would be called under the current
	// prefix when Name is the older one: a request that is open under
	// branchPrefixOld is adopted under its own name rather than opened a
	// second time - a merge request cannot change its source branch.
	PlannedName string `json:"plannedName,omitempty"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	// CommitBody is what the commit carries under its title: the
	// configuration's commitBody, rendered for the branch's first update.
	CommitBody string `json:"commitBody,omitempty"`
	Body       string `json:"body,omitempty"`
	GroupName  string `json:"groupName,omitempty"`

	UpdateKeys []string `json:"updateKeys"`
	Edits      []Edit   `json:"edits,omitempty"`
	Tasks      []Task   `json:"tasks,omitempty"`

	Automerge     bool   `json:"automerge"`
	AutomergeType string `json:"automergeType,omitempty"`
	// AutomergeDirect lets the platform merge the request outright when it
	// will not arm automerge and reports the request mergeable now. Only
	// read where Automerge is set; `automergeDirect: false` turns it off.
	//
	// A pointer, and absent from the plan unless a configuration said
	// something: the default is on, and a plan that printed it everywhere
	// would rewrite every golden file for a behaviour nobody changed.
	AutomergeDirect *bool    `json:"automergeDirect,omitempty"`
	Labels          []string `json:"labels,omitempty"`

	// SuppressedBy is set on a branch the run will not push: every update
	// on it is held, and this is the first reason. The shadow comparator
	// buckets on it, since Renovate's merge requests contain nothing that
	// is held. A branch with it set carries no edits.
	SuppressedBy BlockReason `json:"suppressedBy,omitempty"`
	// HeldWith is the block a member brought onto the whole branch - a
	// schedule window or a dashboard approval is the branch's, not the
	// member's - and the members that were actionable on their own carry
	// it too, with this note.
	HeldWith Block `json:"heldWith,omitzero"`
	// Unlifted are the Lifts of the branch's tasks that the tasks left in
	// place, each with the version the lock still pins - set by the runner
	// after the tasks ran, never by the planner.
	Unlifted []Lift `json:"unlifted,omitempty"`
	// SecurityByLifts says the branch is titled [security] for its lifts
	// alone: every security fix on it is a lock refresh or a bump that
	// moves a transitive package (Update.TransitiveFixes), none a direct
	// advisory. The runner then takes the title back when no lift moved,
	// edits or not - a direct bump is checked by its own install, a lift
	// only by reading the lock back.
	SecurityByLifts bool `json:"securityByLifts,omitempty"`

	Schedule Window `json:"schedule"`
	// MergeWindow is when the branch may be merged automatically: the
	// rules' automergeSchedule where it narrows anything, else their
	// schedule. Set only on an automerging branch with a window, never on
	// a security fix, which merges at any time. The schedule gates
	// creation and an open request is kept current outside it; the merge
	// itself waits for this window, judged again at the moment of merging
	// (runner.mergeWindowOpen) - a plan made at 05:58 says nothing about a
	// merge at 06:10.
	MergeWindow Window `json:"mergeWindow,omitzero"`
	// MergeDelay is how long after its merge request opened the branch
	// may be merged automatically, in minimumReleaseAge's form ("2
	// hours"): vulnerabilityAlerts.automergeMajorDelay, set on a branch
	// carrying a major security fix that automerges, the longest of its
	// members'. Measured from the request's creation, not the release: an
	// advisory often names a fix released long before, and the wait is
	// for a person to see the request before it lands. Judged by the run
	// and the arm watch at the moment of merging, like MergeWindow.
	MergeDelay string          `json:"mergeDelay,omitempty"`
	Existing   *ExistingBranch `json:"existing,omitempty"`

	Prov []Origin `json:"provenance,omitempty"`
}

// Warning is a soft failure recorded in the plan. A datasource that could not
// be reached, an unknown manager, an unsupported template construct: none of
// these fail the run, all of them are visible.
type Warning struct {
	Stage string `json:"stage"`
	File  string `json:"file,omitempty"`
	Msg   string `json:"msg"`
}

// Stats are denominators. They are in the schema because a report that says
// "0 differences" over 0 dependencies looks exactly like one over 3000, and
// the estate has paid for that confusion before.
type Stats struct {
	FilesDiscovered  int `json:"filesDiscovered"`
	DepsExtracted    int `json:"depsExtracted"`
	LookupsIssued    int `json:"lookupsIssued"`
	LookupsFromCache int `json:"lookupsFromCache"`
	UpdatesFound     int `json:"updatesFound"`
	UpdatesBlocked   int `json:"updatesBlocked"`
	BranchesPlanned  int `json:"branchesPlanned"`

	// BranchesForeignCommits counts the branches a run left alone because
	// they carry commits by somebody other than the bot (BlockForeignCommits):
	// a warning to alert on apart from failures. Set by the runner, so a
	// plan that was not executed (whatif) leaves it out.
	BranchesForeignCommits int `json:"branchesForeignCommits,omitempty"`
	// ProjectsSkipped is 1 in the report of a project the run skipped
	// (Plan.Skipped says why) and absent otherwise, so that summing the
	// reports of a partition counts the skipped projects.
	ProjectsSkipped int `json:"projectsSkipped,omitempty"`
}

// SkipReason says why a run skipped a whole project instead of planning it.
type SkipReason string

const (
	// SkipMergeRequestsDisabled: the project has merge requests switched
	// off. Nothing the run would open can be opened, and GitLab answers
	// every merge-request call with 403. Measured 2027-01-01: a freshly
	// created mirror project with merge requests off failed the devops
	// partition's run on all three attempts.
	SkipMergeRequestsDisabled SkipReason = "mergeRequestsDisabled"
	// SkipEmptyRepository: the repository has no commit (or no default
	// branch) yet - nothing to read and nothing to branch from.
	SkipEmptyRepository SkipReason = "emptyRepository"
)

// Plan is the primary artefact. Every run produces one before any write.
type Plan struct {
	SchemaVersion int       `json:"schemaVersion"`
	PinupVersion  string    `json:"pinupVersion"`
	GeneratedAt   time.Time `json:"generatedAt"`
	// ConfigSHA256 lets the shadow comparator refuse to compare a stale
	// artefact against a fresh run.
	ConfigSHA256 string `json:"configSha256,omitempty"`
	Partition    string `json:"partition,omitempty"`

	Repo RepoRef `json:"repo"`
	// Skipped, when set, says the run skipped the project as a whole and
	// why; such a plan has no dependencies, updates or branches, and its
	// stats.projectsSkipped is 1.
	Skipped SkipReason `json:"skipped,omitempty"`

	// Limits are the run-wide caps the configuration set; the runner
	// enforces them and records what they held.
	Limits Limits `json:"limits,omitzero"`
	// Dashboard is whether the configuration asks for the dashboard issue
	// and what it is titled: dependencyDashboard and
	// dependencyDashboardTitle, resolved.
	Dashboard Dashboard `json:"dashboard,omitzero"`
	// Branching is the branch prefix the configuration set and, during a
	// rename, the one it set before: branchPrefix and branchPrefixOld,
	// resolved. The runner counts and prunes under both.
	Branching Branching `json:"branching,omitzero"`

	Deps     []Dependency `json:"deps"`
	Updates  []Update     `json:"updates"`
	Branches []Branch     `json:"branches"`
	Warnings []Warning    `json:"warnings,omitempty"`
	// Unmanaged are the versions the repository pins that nothing here
	// updates: no manager read the line, no annotation claims it. Filled
	// only when the run was asked for coverage (--coverage,
	// PINUP_COVERAGE); empty otherwise, which says nothing either way.
	Unmanaged []Unmanaged `json:"unmanaged,omitempty"`
	// Artifacts lists every artifact manifest the run read
	// (artifactManifests): where it came from, what it held and what became
	// a dependency, so the components in Deps have their denominator and a
	// manifest that could not be read is stated rather than absent.
	Artifacts []ArtifactReport `json:"artifacts,omitempty"`
	Stats     Stats            `json:"stats"`
	// AdvisoryCoverage counts the dependencies the advisory lookup could
	// not ask about, by datasource - the gap the dashboard names so that
	// "no advisory" is never read as "checked". Nil when the run asked
	// no advisory database. In-process only: the dashboard renders it
	// from the plan the run just made; plan.json does not carry it.
	AdvisoryCoverage *AdvisoryCoverage `json:"-"`
	// LockedPackages are the packages a lock pins that no manifest names -
	// the transitive ones the lock advisory check asks about
	// (osvTransitiveAlerts). The run records them in the consumer index so
	// the advisory watch asks about them between full runs too. In-process
	// only, like AdvisoryCoverage: plan.json does not carry them.
	LockedPackages []LockedPackage `json:"-"`
}

// ArtifactReport is one artifact manifest as the run read it.
type ArtifactReport struct {
	// File is the repository file whose build the manifest describes.
	File string `json:"file"`
	// Manifest is the index of the artifactManifests entry.
	Manifest int `json:"manifest"`
	// Source is where the manifest was read from (ArtifactRef.Source).
	Source string `json:"source"`
	Format string `json:"format"`
	// Components counts every component the manifest names; Watched the
	// ones that became dependencies; Declared the ones a line of the file
	// already declares, which stay with that line; Skipped the rest by
	// purl type, or "no-version" for a component without one.
	Components int            `json:"components"`
	Watched    int            `json:"watched"`
	Declared   int            `json:"declared"`
	Skipped    map[string]int `json:"skipped,omitempty"`
	// Err is why the manifest could not be read or parsed; the run goes
	// on without it.
	Err string `json:"err,omitempty"`
}

// LockedPackage is one transitive package of a lock: the datasource its
// manager's packages come from, its name and resolved version, and the
// lock that pins it.
type LockedPackage struct {
	Datasource, PackageName, Version, Versioning, Lock string
}

// AdvisoryCoverage is how much of a plan's dependencies the advisory
// lookup reached.
type AdvisoryCoverage struct {
	// Asked counts the dependencies sent to an advisory source.
	Asked int
	// NotCovered counts, by datasource, the dependencies nothing covers:
	// no advisory source was asked and no withdrawal list speaks for them.
	NotCovered map[string]int
	// WithdrawalOnly counts, by datasource, the dependencies no advisory
	// source was asked about but a withdrawal list speaks for.
	WithdrawalOnly map[string]int
	// Reasons counts, by reason (model.ReasonNoEcosystem, …), why the
	// dependencies in NotCovered and WithdrawalOnly were not asked.
	Reasons map[string]int
}

// Uncovered is the total of NotCovered.
func (c *AdvisoryCoverage) Uncovered() int {
	n := 0
	for _, v := range c.NotCovered {
		n += v
	}
	return n
}

// Unmanaged is one pinned version in the repository no run updates: an
// image reference or a three-part *_VERSION variable, at a line no
// dependency of the plan sits on. See advise.UnmanagedPins for what counts.
type Unmanaged struct {
	File  string `json:"file"`
	Line  int    `json:"line"`
	Value string `json:"value"`
}

// Limits are the run-wide caps from the configuration. Zero means none.
// Dashboard is the resolved dashboard configuration.
type Dashboard struct {
	Enabled bool   `json:"enabled"`
	Title   string `json:"title,omitempty"`
}

// Branching is the resolved branch naming. PrefixOld is empty unless the
// configuration is in the middle of a rename.
type Branching struct {
	Prefix    string `json:"prefix,omitempty"`
	PrefixOld string `json:"prefixOld,omitempty"`
}

// Prefixes lists the prefixes a run looks at, the current one first.
func (b Branching) Prefixes() []string {
	var out []string
	for _, p := range []string{b.Prefix, b.PrefixOld} {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

type Limits struct {
	PRHourlyLimit     int `json:"prHourlyLimit"`
	PRConcurrentLimit int `json:"prConcurrentLimit"`
	// PRConcurrentLimitIgnoreLabels (pinup's own) names labels whose open
	// requests do not count against prConcurrentLimit: requests that wait for
	// a person by design and would otherwise hold a slot for weeks.
	PRConcurrentLimitIgnoreLabels []string `json:"prConcurrentLimitIgnoreLabels,omitempty"`
	// RebaseWhen is the configuration's rebaseWhen when it is "conflicted",
	// the one value that changes what the run does (runner.Options.RebaseWhen);
	// empty otherwise.
	RebaseWhen string `json:"rebaseWhen,omitempty"`
	// NoRebaseFailedSecurity is set when the configuration's
	// rebaseFailedSecurity (pinup's own) is false: a security request
	// whose pipeline failed is then not rebuilt for a moved base
	// (runner.Options.RebaseFailedSecurity). Unset, it is, and the plan
	// does not say so.
	NoRebaseFailedSecurity bool `json:"noRebaseFailedSecurity,omitempty"`
}

// Sort puts a plan in canonical order. Determinism is asserted rather than
// hoped for: the same repository planned twice in one process must produce the
// same bytes, which catches map-iteration order that a single run passes by
// luck.
func (p *Plan) Sort() {
	slices.SortStableFunc(p.Deps, func(a, b Dependency) int {
		if c := cmp.Compare(a.File, b.File); c != 0 {
			return c
		}
		if c := cmp.Compare(a.Locus.ValueStart, b.Locus.ValueStart); c != 0 {
			return c
		}
		return cmp.Compare(a.DepName, b.DepName)
	})
	slices.SortStableFunc(p.Updates, func(a, b Update) int {
		return cmp.Compare(a.Key(), b.Key())
	})
	// A branch that fixes a CVE CISA lists as exploited comes first: the
	// runner works the branches in this order, and that fix must not queue
	// behind routine updates. Otherwise by name.
	exploited := map[string]bool{}
	for _, u := range p.Updates {
		if len(u.ExploitedFix()) > 0 {
			exploited[u.Key()] = true
		}
	}
	fixes := func(b Branch) bool {
		return slices.ContainsFunc(b.UpdateKeys, func(k string) bool { return exploited[k] })
	}
	slices.SortStableFunc(p.Branches, func(a, b Branch) int {
		if fa, fb := fixes(a), fixes(b); fa != fb {
			if fa {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.Name, b.Name)
	})
	for i := range p.Branches {
		slices.Sort(p.Branches[i].UpdateKeys)
		slices.SortStableFunc(p.Branches[i].Edits, func(a, b Edit) int {
			if c := cmp.Compare(a.File, b.File); c != 0 {
				return c
			}
			return cmp.Compare(a.Start, b.Start)
		})
	}
	slices.SortStableFunc(p.Artifacts, func(a, b ArtifactReport) int {
		if c := cmp.Compare(a.File, b.File); c != 0 {
			return c
		}
		return cmp.Compare(a.Manifest, b.Manifest)
	})
	slices.SortStableFunc(p.Warnings, func(a, b Warning) int {
		if c := cmp.Compare(a.Stage, b.Stage); c != 0 {
			return c
		}
		return cmp.Compare(a.Msg, b.Msg)
	})
}

// Validate enforces the invariants a plan must satisfy to be believable.
//
// The important one is the last: a dependency that yields no update must say
// why. A plan full of silent absences is the shape of a check that stopped
// checking, and the golden tests would not notice.
func (p *Plan) Validate() error {
	if p.SchemaVersion != SchemaVersion {
		return fmt.Errorf("schemaVersion %d, want %d", p.SchemaVersion, SchemaVersion)
	}
	updated := make(map[string]bool, len(p.Updates))
	known := make(map[string]bool, len(p.Updates))
	for _, u := range p.Updates {
		if u.DepKey == "" {
			return fmt.Errorf("update for %q has no depKey", u.Dep.DepName)
		}
		updated[u.DepKey] = true
		if known[u.Key()] {
			return fmt.Errorf("update %s appears twice in the plan", u.Key())
		}
		known[u.Key()] = true
		if u.Blocked() && u.SuppressedBy == "" {
			return fmt.Errorf("update %s is blocked but names no suppressedBy", u.DepKey)
		}
	}
	for _, d := range p.Deps {
		if !updated[d.Key()] && d.SkipReason == "" {
			return fmt.Errorf("dependency %s produced neither an update nor a skipReason", d.Key())
		}
	}
	for _, b := range p.Branches {
		if len(b.UpdateKeys) == 0 {
			return fmt.Errorf("branch %s carries no updates", b.Name)
		}
		for _, k := range b.UpdateKeys {
			if !known[k] {
				return fmt.Errorf("branch %s references unknown update %s", b.Name, k)
			}
		}
	}
	return nil
}

// WritePlan renders a plan canonically: two-space indent, a trailing newline,
// sorted. Byte-identical output for identical input is the contract the golden
// tests rest on.
func WritePlan(w io.Writer, p *Plan) error {
	p.Sort()
	// Empty lists are written as [], never null: a reader that ranges over
	// "updates": null sees nothing either way, but a schema check and a
	// human do not, and the two spellings would make two identical plans
	// differ by bytes.
	if p.Deps == nil {
		p.Deps = []Dependency{}
	}
	if p.Updates == nil {
		p.Updates = []Update{}
	}
	if p.Branches == nil {
		p.Branches = []Branch{}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	// Plan content is data, never markup; escaping < and > would make the
	// golden files unreadable and diff badly.
	enc.SetEscapeHTML(false)
	if err := enc.Encode(p); err != nil {
		return err
	}
	_, err := w.Write(buf.Bytes())
	return err
}

// ReadPlan parses a plan and checks its invariants.
func ReadPlan(r io.Reader) (*Plan, error) {
	var p Plan
	dec := json.NewDecoder(r)
	// An unknown field is a schema drift, and silently dropping it is how a
	// reader and a writer stop agreeing without anyone noticing.
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return nil, err
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	return &p, nil
}
