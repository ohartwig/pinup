// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package model

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

// UpdateType classifies an update by what the version strings say. The names
// match Renovate's updateType so existing matchUpdateTypes rules keep working.
type UpdateType uint8

const (
	UpdateUnknown UpdateType = iota
	UpdateMajor
	UpdateMinor
	UpdatePatch
	UpdateDigest
	UpdatePin
	UpdatePinDigest
	UpdateRollback
	UpdateReplacement
	UpdateBump
	UpdateLockFileMaintenance
	// UpdateCompatibility is ours: a newer compatibility segment for the same
	// version, e.g. 22-alpine3.20 -> 22-alpine3.21. Off by default, and never
	// across a compatibility family.
	UpdateCompatibility
	// UpdateMajorAvailable is ours: a rolling major reference (@1) with a
	// newer major published. It is reported, never edited - adopting a major
	// is a deliberate act.
	UpdateMajorAvailable
)

// Renovate reports the update type Renovate would have used for the same
// change: majorAvailable is a major to every rule, template and per-type
// configuration object written for Renovate, and only the plan and the
// policy know the difference.
func (t UpdateType) Renovate() UpdateType {
	if t == UpdateMajorAvailable {
		return UpdateMajor
	}
	return t
}

var updateTypeNames = map[UpdateType]string{
	UpdateUnknown:             "unknown",
	UpdateMajor:               "major",
	UpdateMinor:               "minor",
	UpdatePatch:               "patch",
	UpdateDigest:              "digest",
	UpdatePin:                 "pin",
	UpdatePinDigest:           "pinDigest",
	UpdateRollback:            "rollback",
	UpdateReplacement:         "replacement",
	UpdateBump:                "bump",
	UpdateLockFileMaintenance: "lockFileMaintenance",
	UpdateCompatibility:       "compatibility",
	UpdateMajorAvailable:      "majorAvailable",
}

func (u UpdateType) String() string {
	if s, ok := updateTypeNames[u]; ok {
		return s
	}
	return "unknown"
}

func (u UpdateType) MarshalJSON() ([]byte, error) { return json.Marshal(u.String()) }

func (u *UpdateType) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	for k, v := range updateTypeNames {
		if v == s {
			*u = k
			return nil
		}
	}
	return fmt.Errorf("unknown updateType %q", s)
}

// ParseUpdateType is the inverse of String, for config parsing.
func ParseUpdateType(s string) (UpdateType, bool) {
	for k, v := range updateTypeNames {
		if v == s {
			return k, true
		}
	}
	return UpdateUnknown, false
}

// Risk is a severity ordering, used for both the declared and the effective
// label. It exists separately from UpdateType because the comparison
// "stricter of the two wins" needs an order, and UpdateType has none.
type Risk uint8

const (
	RiskUnknown Risk = iota // no analyzer ran; rules on it do not fire
	RiskPatch
	RiskMinor
	RiskMajor
	// RiskBreakingValues is what an analyzer reports when the version numbers
	// promise compatibility but the content does not - a removed or renamed
	// values key, say.
	RiskBreakingValues
)

var riskNames = map[Risk]string{
	RiskUnknown:        "unknown",
	RiskPatch:          "patch",
	RiskMinor:          "minor",
	RiskMajor:          "major",
	RiskBreakingValues: "breaking-values",
}

func (r Risk) String() string {
	if s, ok := riskNames[r]; ok {
		return s
	}
	return "unknown"
}

func (r Risk) MarshalJSON() ([]byte, error) { return json.Marshal(r.String()) }

func (r *Risk) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	for k, v := range riskNames {
		if v == s {
			*r = k
			return nil
		}
	}
	return fmt.Errorf("unknown risk %q", s)
}

// Stricter returns the higher of two risks - the rule from the spec, made a
// function so no caller has to re-derive it.
//
// RiskUnknown is the zero value and loses to everything, which is why an
// effective label that was never computed cannot relax anything.
func Stricter(a, b Risk) Risk {
	if a > b {
		return a
	}
	return b
}

// BlockReason names why an update is not being acted on.
type BlockReason string

const (
	BlockMinimumReleaseAge BlockReason = "minimumReleaseAge"
	BlockSchedule          BlockReason = "schedule"
	BlockHourlyLimit       BlockReason = "hourlyLimit"
	BlockConcurrentLimit   BlockReason = "concurrentLimit"
	BlockDashboardApproval BlockReason = "dependencyDashboardApproval"
	BlockDisabled          BlockReason = "disabled"
	BlockAllowedVersions   BlockReason = "allowedVersions"
	BlockInternalChecks    BlockReason = "internalChecksFilter"
	// BlockPluginRequired holds an update this version of pinup can plan
	// but not carry out: a lock-file refresh needs the package manager in a
	// container, and until that plugin exists the plan says so rather than
	// pretending the branch was pushed.
	BlockPluginRequired BlockReason = "pluginRequired"
	// BlockRollingMajor holds a majorAvailable update: the current value is
	// a bare major (`@1`), GitLab's shorthand for the newest release of
	// that major, so a newer major is reported and never written - adopting
	// it is a decision with a rollout behind it, not a line a bot rewrites.
	BlockRollingMajor BlockReason = "rollingMajor"
	// BlockTaskRefused holds a branch whose post-upgrade command the
	// allowlist does not admit. Renovate skips the command and pushes the
	// branch anyway - which is how the estate lost every first-party lock
	// refresh for weeks without a red job; pinup holds the branch and
	// names the command instead.
	BlockTaskRefused BlockReason = "taskRefused"
	// BlockEditRefused holds a branch one of whose manifest edits its
	// manager refused - the file changed since extraction, a digest-pinned
	// reference without a digest for the new value. Before 2026-10-15 the
	// refusal was a warning and the branch went out with whatever else it
	// had, which for a melange recipe is the raise-epoch task alone: seven
	// merge requests "update caddy-fs-s3cache to v1.0.2" in
	// devops/wolfi-packages moved the epoch and never the tag, and each
	// one rebuilt and rolled the whole image chain. Half a branch is worse
	// than none; the warning still names the edit and why.
	BlockEditRefused BlockReason = "editRefused"
	// BlockNothingToRefresh holds a task-only branch - a lock file
	// maintenance - whose tool ran and changed nothing: the lock is
	// current, there is nothing to commit and nothing to open. The plan
	// says so rather than naming a branch that nobody will ever see
	// (measured 2026-09-16: sixteen such branches read as pinup-only in
	// the comparison once Renovate no longer refreshed the same locks).
	BlockNothingToRefresh BlockReason = "nothingToRefresh"
	// BlockScopeUnchanged holds a branch whose postUpgradeTasks set
	// dropWhenUnchanged and changed nothing inside their fileFilters, while
	// files inside them exist: the edits would land without the change the
	// tasks are there to produce. A golden image's snapshot pin moves
	// with every new snapshot; the image's package lock (koh-lock/) moves
	// only when a package it installs does, and only then is the bump
	// worth a build. Not settled: an open request for the branch stays
	// as it is - not updated, not closed - and the next snapshot that
	// moves the lock writes the branch again.
	BlockScopeUnchanged BlockReason = "scopeUnchanged"
	// BlockPublishFailed marks a branch the run tried to write and could
	// not - a push refused, a task whose output left its scope, a merge
	// request the platform declined. The warning names the step and the
	// error; the branch carries the reason so that a reader of the plan
	// does not take it for one nobody acted on.
	BlockPublishFailed BlockReason = "publishFailed"
	// BlockForeignCommits holds a branch that carries commits by somebody
	// other than the bot - a person's or an agent's fix pushed onto it.
	// The branch is theirs now and is not rebuilt; its request stays as
	// it is. Not a failure: until 2027-01-01 it was publishFailed, and the
	// full run failed the whole partition job over one branch that was
	// exactly where its author wanted it. Not settled either: prune keeps
	// the request.
	BlockForeignCommits BlockReason = "foreignCommits"
	// BlockClosedByHand marks a branch whose merge request a person closed
	// without merging, and whose edits are still exactly what the plan
	// would open again. Renovate calls that request ignored and does not
	// recreate it until the update changes - a newer version, another
	// file. Until 2026-09-17 the run only read the history for reverts
	// (mergedBefore) and would have reopened nozzleops/platform!41-45 the
	// hour after they were closed on purpose.
	BlockClosedByHand BlockReason = "closedByHand"
	// BlockNarrowedRun holds a group branch in a run narrowed to one
	// package (the fast lane, --package). Such a run looks that package up
	// and marks every other dependency skipped, so it sees only part of a
	// group; rewritten from that, the branch lost its other members.
	// Measured 2026-09-26: the fast lane for a php-runtime release rebuilt
	// four TYPO3 sites' "apk" group with the runtime alone, dropping the
	// php and config.platform.php updates it carried, and both checks went
	// red. The full scan and the push runs write group branches.
	// Since 2026-10-03 a narrowed run first widens to the members of an
	// open group and writes the branch whole; this reason remains for the
	// branch it could not plan whole (a member's lookup failed) and for a
	// member's update that belongs to another branch.
	BlockNarrowedRun BlockReason = "narrowedRun"
)

// Settled reports whether a reason is the configuration's verdict on an
// update rather than a wait: `enabled: false`, a version outside
// allowedVersions. Every other reason passes - an age is reached, a window
// opens, a limit frees up, somebody approves, a plugin arrives. A branch
// held for a settled reason will not be written as it stands, so a request
// already open for it proposes what the configuration now refuses
// (measured 2026-09-23: yasrt/cli!46 and pinup/pinup!16 pinned CI
// components that the rolling-major rollout had moved to @1 and @2, open
// for five days under branches the plan named as disabled).
func (r BlockReason) Settled() bool {
	return r == BlockDisabled || r == BlockAllowedVersions
}

// Evidence is one observation an analyzer made between two versions: what
// it compared, the two values, and what it concluded from them. A row of
// the evidence table in the merge request.
type Evidence struct {
	// Kind names the comparison: "appVersion", "values", "kubeVersion",
	// "dependencies".
	Kind string `json:"kind"`
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
	// Note is the conclusion in words: "major", "3 keys removed: a, b, c".
	Note string `json:"note"`
}

// Block is one reason an update is held, with the rule that held it. Every
// held update carries at least one; that is what lets a merge-request body say
// what is pending and when it thaws.
type Block struct {
	Reason BlockReason `json:"reason"`
	// Until is the zero time for a block that is not time-based.
	Until time.Time `json:"until,omitzero"`
	Org   Origin    `json:"origin"`
	Note  string    `json:"note,omitempty"`
}

// TimeSource records where an update's release age came from. It is in the
// plan because a held update whose age was guessed is a different fact from
// one whose age was published.
type TimeSource string

const (
	TimeFromDatasource TimeSource = "datasource"
	TimeFromFirstSeen  TimeSource = "firstseen"
	TimeUnknown        TimeSource = "unknown"
)

// Update is one proposed change to one dependency.
type Update struct {
	DepKey string     `json:"depKey"`
	Dep    Dependency `json:"dep"`

	// NewValue is exactly the bytes written into Dep.Locus. NewVersion is the
	// version those bytes denote; for a range they differ.
	NewValue   string `json:"newValue"`
	NewVersion string `json:"newVersion,omitempty"`
	NewDigest  string `json:"newDigest,omitempty"`

	Type UpdateType `json:"updateType"`

	// Declared comes from the version strings, always. Effective comes from an
	// analyzer and stays RiskUnknown unless one ran.
	Declared  Risk `json:"declared"`
	Effective Risk `json:"effective"`
	// Analyzer names the analyzer that set Effective; Evidence is what it
	// saw, rendered into the merge request so a reader can check the label
	// against the facts rather than take it.
	Analyzer string     `json:"analyzer,omitempty"`
	Evidence []Evidence `json:"evidence,omitempty"`

	ReleaseTime time.Time  `json:"releaseTime,omitzero"`
	TimeSource  TimeSource `json:"timeSource"`

	// LockOnly marks an update that changes no manifest byte: the range
	// already admits the new version, and the strategy is update-lockfile,
	// so the lock file is what moves - through the manager's lock-refresh
	// task, naming this dependency.
	LockOnly bool `json:"lockOnly,omitempty"`
	// Stream, on a majorAvailable update, names the sibling package of a
	// higher series the dependency's index carries (kubectl-1.37 beside
	// kubectl-1.36): the series is the name, so the move is reported, never
	// written. NewValue is that package's newest version.
	Stream string `json:"stream,omitempty"`

	// AgeWaived marks an update internalChecksFilter "flexible" offered
	// although no release satisfied the minimum age: the policy does not
	// hold it for its age.
	AgeWaived bool `json:"ageWaived,omitempty"`

	// SecurityFix marks an update planned to clear the dependency's
	// advisories: the lowest release at or above its vulnerability bound.
	// The vulnerabilityAlerts configuration overlays such an update - its
	// own branch, labels, no release age, no schedule.
	SecurityFix bool `json:"securityFix,omitempty"`
	// TransitiveFixes are the advisories on packages of the dependency's
	// lock that no manifest names (osvTransitiveAlerts) and that this bump
	// moves to a fixed version: the new version requires the package at a
	// range its locked, vulnerable version falls outside, and a fixed one
	// inside (vitest 4.1.12 requires @vitest/mocker 4.1.12 exactly, and
	// GHSA-qxg6-89mg-rqv8 is fixed there). Such an update is a SecurityFix
	// that keeps its own branch - its group, if it has one - and takes the
	// vulnerabilityAlerts keys a security lock refresh takes. Empty for
	// every other update, a direct security fix included.
	TransitiveFixes []Advisory `json:"transitiveFixes,omitempty"`

	// Notes are the source repository's release notes between the current
	// and the new version, newest first, filled for an update that will be
	// acted on when the source is a forge pinup reads. CompareURL is the
	// forge's diff page between the two versions, "" for an unknown source.
	Notes      []ReleaseNote `json:"notes,omitempty"`
	CompareURL string        `json:"compareUrl,omitempty"`

	// Blocks is empty for an update that will be acted on.
	Blocks []Block `json:"blocks,omitempty"`

	// SuppressedBy mirrors the first block's reason, or is empty. The shadow
	// comparator buckets on it: pinup plans entries that are not merge
	// requests yet, and Renovate's observable output contains none of them.
	SuppressedBy BlockReason `json:"suppressedBy,omitempty"`
}

// ReleaseNote is one release of a dependency's source repository as the
// forge publishes it: the tag, the title, the body as written, and where
// it lives.
type ReleaseNote struct {
	Version   string    `json:"version"`
	Title     string    `json:"title,omitempty"`
	Body      string    `json:"body,omitempty"`
	URL       string    `json:"url,omitempty"`
	Published time.Time `json:"published,omitzero"`
}

// Key identifies one update within a plan: the dependency and the value
// it moves to. A dependency with a minor and a major proposed has two
// updates on two branches, and a branch refers to exactly one of them.
func (u Update) Key() string {
	k := u.DepKey + ">" + u.NewValue
	if u.NewDigest != "" {
		k += "@" + u.NewDigest
	}
	if u.Type == UpdateLockFileMaintenance {
		k += "#" + u.Type.String()
	}
	return k
}

func (u Update) Blocked() bool { return len(u.Blocks) > 0 }

// ExploitedFix names the CVEs CISA lists as exploited that this update
// closes: a security fix's own advisories with a KEV mark, and those of the
// transitive packages it moves. nil for any other update, including an
// ordinary bump of the same dependency.
func (u Update) ExploitedFix() []string {
	if !u.SecurityFix {
		return nil
	}
	out := u.Dep.ExploitedCVEs()
	for _, a := range u.TransitiveFixes {
		if a.Exploited != nil && !slices.Contains(out, a.Exploited.CVE) {
			out = append(out, a.Exploited.CVE)
		}
	}
	return out
}

// AutomergeRisk is the risk an automerge decision must be taken against:
// the stricter of declared and effective, unless a rule trusts the effective
// label. Phase 1 leaves Effective at RiskUnknown throughout, which makes this
// return Declared - the safe reading.
func (u Update) AutomergeRisk(trustEffective bool) Risk {
	if trustEffective && u.Effective != RiskUnknown {
		return u.Effective
	}
	return Stricter(u.Declared, u.Effective)
}
